package feature_test

import (
	"fmt"
	"os"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"golang.org/x/crypto/ssh"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func TestLiveR2Recovery(t *testing.T) {
	if os.Getenv("RUN_R2_RECOVERY_TEST") != "1" {
		t.Skip("requires a dedicated private R2 test bucket")
	}
	recovery := secret()
	newClient := func() *laraveltest.Client {
		env := map[string]string{
			"VAULT_KEYS":                  secret(),
			"RECOVERY_KEYS":               recovery,
			"AWS_DEFAULT_REGION":          "auto",
			"AWS_USE_PATH_STYLE_ENDPOINT": "true",
		}
		for _, name := range []string{"AWS_ENDPOINT", "AWS_BUCKET", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY"} {
			value := os.Getenv("TEST_" + name)
			if value == "" {
				t.Fatalf("missing TEST_%s", name)
			}
			env[name] = value
		}
		return tests.New(t, laraveltest.Env(env))
	}
	source := newClient()
	ctx := source.Context()
	owner := source.Create(factories.User, func(u *models.User) { u.Email = "recovery@example.org" })
	key, err := services.From(ctx).Vault.GenerateKey(owner.ID, "disposable", "ecdsa-p384", "recovery@example.org")
	must(t, err)
	must(t, model.Create(ctx, &key))
	uploadErr := jobs.StartBackup(ctx, owner.ID)
	b, err := model.Query[models.Backup]().First(ctx)
	must(t, err)
	defer func() {
		if err := storage.Use("s3").Delete(ctx, b.ObjectKey); err != nil {
			t.Errorf("could not remove test object %s", b.ObjectKey)
		}
	}()
	must(t, uploadErr)
	verifyArchiveRecovery(t, newClient(), owner.Email, b.ObjectKey, key)
}

func verifyArchiveRecovery(t *testing.T, target *laraveltest.Client, email, path string, original models.SSHKey) {
	t.Helper()
	target.AssertDatabaseEmpty("backups")
	target.AssertDatabaseEmpty("ssh_keys")
	target.Create(factories.User)
	user := target.Create(factories.User, func(u *models.User) { u.Email = email })
	account := laraveltest.Answer("Verified account email", email)
	object := laraveltest.Answer("Archive path", path)
	target.Command("vault:restore", account, object, laraveltest.Answer("Restore these keys?", "no")).
		AssertSuccessful().AssertOutputContains(path).AssertOutputContains("1 new, 0 already present")
	target.AssertDatabaseEmpty("ssh_keys")
	target.Command("vault:restore", account, object, laraveltest.Answer("Restore these keys?", "yes")).
		AssertSuccessful().AssertOutputContains("Restore complete")
	restored, err := models.KeysFor(user.ID).First(target.Context())
	must(t, err)
	if restored.KeyVersion == original.KeyVersion || restored.Fingerprint != original.Fingerprint || restored.PublicKey != original.PublicKey || restored.Name != original.Name {
		t.Fatal("restored key does not match original or uses previous vault key")
	}
	response := target.ActingAs(&user).PostJSON(fmt.Sprintf("/keys/%d/download", restored.ID), map[string]string{"password": "password"}).AssertOK()
	signer, err := ssh.ParsePrivateKey([]byte(response.Body))
	must(t, err)
	if ssh.FingerprintSHA256(signer.PublicKey()) != original.Fingerprint {
		t.Fatal("restored private key has an unexpected fingerprint")
	}
	target.Command("vault:restore", account, object).AssertSuccessful().AssertOutputContains("0 new, 1 already present")
	target.AssertDatabaseCount("ssh_keys", 1)
}
