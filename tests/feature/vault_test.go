package feature_test

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"
	"golang.org/x/crypto/ssh"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func secret() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

func vaultClient(t *testing.T, recovery string) *laraveltest.Client {
	return tests.New(t, laraveltest.Env(map[string]string{"VAULT_KEYS": secret(), "RECOVERY_KEYS": recovery, "AWS_BUCKET": "test", "AWS_ACCESS_KEY_ID": "test", "AWS_SECRET_ACCESS_KEY": secret(), "AWS_ENDPOINT": "https://storage.invalid"}), laraveltest.FakeDisk("s3"))
}

func TestLogin(t *testing.T) {
	c := vaultClient(t, secret())
	c.Get("/").AssertRedirect("/login")
	c.Get("/login").AssertOK().AssertInertia("Login")
	u := c.Create(factories.User, func(u *models.User) { u.Email = "alice@example.org" })
	c.Post("/login", url.Values{"email": {u.Email}, "password": {"incorrect"}}).AssertInvalid("email")
	c.Post("/login", url.Values{"email": {u.Email}, "password": {"password"}}).AssertRedirect("/")
	c.Get("/").AssertOK().AssertInertia("Vault")
	c.Post("/logout", nil).AssertRedirect("/login")
	c.Get("/").AssertRedirect("/login")
}

func TestVault(t *testing.T) {
	c := vaultClient(t, secret())
	u := c.Create(factories.User)
	c = c.ActingAs(&u)
	form := url.Values{"name": {"  workstation  "}}
	c.Post("/keys", url.Values{"name": {"  "}}).AssertInvalid("name")
	c.Post("/keys", form).AssertOK()
	key, err := models.KeysFor(u.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if key.Name != "workstation" {
		t.Fatal("name not trimmed")
	}
	path := fmt.Sprintf("/keys/%d", key.ID)
	c.Post("/keys", form).AssertInvalid("name")
	c.PostJSON(path+"/download", map[string]string{"password": "wrong"}).AssertInvalid("password")
	res := c.Post(path+"/download", url.Values{"password": {"password"}}).AssertOK().AssertHeader("Cache-Control", "no-store")
	signer, err := ssh.ParsePrivateKey([]byte(res.Body))
	if err != nil {
		t.Fatal(err)
	}
	if ssh.FingerprintSHA256(signer.PublicKey()) != key.Fingerprint || strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))) != key.PublicKey {
		t.Fatal("key mismatch")
	}
	c.Patch(path, url.Values{"name": {"laptop"}}).AssertRedirect(path)
	page := c.Get(path).AssertOK()
	if strings.Contains(page.Body, key.PrivateKeyCiphertext) || strings.Contains(page.Body, "PRIVATE KEY") || strings.Contains(key.PrivateKeyCiphertext, "PRIVATE KEY") || !strings.Contains(page.Body, key.Fingerprint) {
		t.Fatal("unexpected key disclosure or missing fingerprint")
	}
	other := c.Create(factories.User)
	c = c.ActingAs(&other)
	c.Get(path).AssertNotFound()
	c.Patch(path, form).AssertNotFound()
	c.DeleteJSON(path, map[string]string{"name": "workstation"}).AssertNotFound()
	c.Post(path+"/download", url.Values{"password": {"password"}}).AssertNotFound()
	c = c.ActingAs(&u)
	c.DeleteJSON(path, map[string]string{"name": "workstation"}).AssertInvalid("name")
	c.DeleteJSON(path, map[string]string{"name": "laptop"}).AssertRedirect("/")
	c.Get(path).AssertNotFound()
}

func TestSecretBoundaries(t *testing.T) {
	var logs bytes.Buffer
	vaultKey, recovery, password := secret(), secret(), secret()
	c := tests.New(t, laraveltest.Env(map[string]string{"VAULT_KEYS": vaultKey, "RECOVERY_KEYS": recovery}),
		laraveltest.OptionFunc(func(_ testing.TB, o *laravel.Options) {
			o.Logger = slog.New(web.LogHandler(slog.NewTextHandler(&logs, nil)))
		}))
	u := c.Create(factories.User)
	guest := c
	c = c.ActingAs(&u)
	for _, path := range []string{"/keys", "/backups"} {
		guest.PostJSON(path, nil).AssertUnauthorized()
	}
	c.PostJSON("/keys", map[string]string{"name": "local"}).AssertOK()
	key, err := models.KeysFor(u.ID).First(c.Context())
	must(t, err)
	path := fmt.Sprintf("/keys/%d/download", key.ID)
	guest.PostJSON(path, nil).AssertUnauthorized()
	guest.GetJSON(strings.TrimSuffix(path, "/download")).AssertUnauthorized()
	guest.PatchJSON(strings.TrimSuffix(path, "/download"), nil).AssertUnauthorized()
	guest.DeleteJSON(strings.TrimSuffix(path, "/download")).AssertUnauthorized()
	res := c.PostJSON(path, map[string]string{"password": "password"}).AssertOK()
	for range 4 {
		c.PostJSON(path, map[string]string{"password": password}).AssertInvalid("password")
	}
	c.PostJSON(path, map[string]string{"password": password}).AssertStatus(429)
	for _, value := range []string{password, vaultKey, recovery, key.PrivateKeyCiphertext, res.Body, "OPENSSH PRIVATE KEY"} {
		if strings.Contains(logs.String(), value) {
			t.Fatal("sensitive log output")
		}
	}
	key.UserID++
	if _, err := services.From(c.Context()).Vault.Download(key); err == nil {
		t.Fatal("owner substitution accepted")
	}
}

func TestKeyRotation(t *testing.T) {
	old, active := secret(), secret()
	original := tests.New(t, laraveltest.Env(map[string]string{"VAULT_KEYS": old}))
	u := original.Create(factories.User)
	key, err := services.From(original.Context()).Vault.Generate(u.ID, "archive")
	must(t, err)
	rotated := tests.New(t, laraveltest.Env(map[string]string{"VAULT_KEYS": active + "," + old, "RECOVERY_KEYS": old}))
	s := services.From(rotated.Context())
	if s.Recovery.Ready() {
		t.Fatal("reused recovery key accepted")
	}
	_, err = s.Vault.Download(key)
	must(t, err)
	next, err := s.Vault.Generate(u.ID, "current")
	must(t, err)
	if next.KeyVersion == key.KeyVersion {
		t.Fatal("retired version used for new key")
	}
	if _, err = services.From(original.Context()).Vault.Download(next); err == nil {
		t.Fatal("unexpected decryption with retired key")
	}
}
