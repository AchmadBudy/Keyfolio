package feature_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestSignedArchiveAndCLIRecovery(t *testing.T) {
	var mu sync.Mutex
	var data []byte
	var path string
	corrupt := true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if !strings.Contains(r.Header.Get("Authorization"), "/auto/s3/aws4_request") {
			t.Error("missing signed S3 request")
			w.WriteHeader(403)
			return
		}
		switch {
		case r.Method == "PUT" && strings.HasPrefix(r.URL.Path, "/vault/backups/v1/"):
			path = strings.TrimPrefix(r.URL.Path, "/vault/")
			var err error
			data, err = io.ReadAll(r.Body)
			if err != nil || len(data) == 0 || bytes.Contains(data, []byte("PRIVATE KEY")) {
				t.Error("invalid upload")
			}
		case r.Method == "GET" && r.URL.Query().Get("list-type") == "2":
			if r.URL.Query().Get("prefix") != "backups/v1/" {
				t.Error("incorrect archive prefix")
			}
			fmt.Fprintf(w, "<ListBucketResult><Contents><Key>%s</Key></Contents></ListBucketResult>", path)
		case r.Method == "HEAD" && r.URL.Path == "/vault/"+path:
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
		case r.Method == "GET" && r.URL.Path == "/vault/"+path:
			if corrupt {
				w.Write([]byte("truncated"))
				corrupt = false
				return
			}
			w.Write(data)
		default:
			t.Errorf("unexpected storage request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	recovery := secret()
	newClient := func() *laraveltest.Client {
		return tests.New(t, laraveltest.Env(map[string]string{
			"VAULT_KEYS":                  secret(),
			"RECOVERY_KEYS":               recovery,
			"AWS_ENDPOINT":                server.URL,
			"AWS_BUCKET":                  "vault",
			"AWS_ACCESS_KEY_ID":           "test",
			"AWS_SECRET_ACCESS_KEY":       secret(),
			"AWS_DEFAULT_REGION":          "auto",
			"AWS_USE_PATH_STYLE_ENDPOINT": "true",
		}))
	}
	c := newClient()
	password := secret()
	c.Command("vault:user", laraveltest.Answer("Email", "test@example.org"), laraveltest.Answer("Password (12–72 bytes)", password), laraveltest.Answer("Repeat password", password)).AssertSuccessful().AssertOutputMissing(password)
	ctx := c.Context()
	user, err := model.Query[models.User]().First(ctx)
	must(t, err)
	key, err := services.From(ctx).Vault.Generate(user.ID, "test")
	must(t, err)
	must(t, model.Create(ctx, &key))
	if err := jobs.StartBackup(ctx, user.ID); err == nil {
		t.Fatal("expected failed readback")
	}
	b, err := model.Query[models.Backup]().First(ctx)
	must(t, err)
	if b.Status != "failed" {
		t.Fatal("corrupt read-back accepted")
	}
	must(t, jobs.Backup{BackupID: b.ID}.Handle(ctx))
	verifyArchiveRecovery(t, newClient(), user.Email, b.ObjectKey, key)
}

func TestMissingVaultKeyFailsClosed(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"VAULT_KEYS": "", "RECOVERY_KEYS": "", "AWS_BUCKET": ""}))
	u := c.Create(factories.User)
	c.ActingAs(&u).PostJSON("/keys", map[string]string{"name": "test"}).AssertInvalid("name")
	c.ActingAs(&u).PostJSON("/backups", nil).AssertInvalid("backup")
	c.AssertDatabaseCount("ssh_keys", 0)
	c.AssertDatabaseCount("backups", 0)
}
