package feature_test

import (
	"bytes"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestRestoreIntoFreshVault(t *testing.T) {
	recovery := secret()
	c := vaultClient(t, recovery)
	u := c.Create(factories.User)
	ctx := c.Context()
	vault := services.From(ctx).Vault
	key, err := vault.Generate(u.ID, "laptop")
	must(t, err)
	must(t, model.Create(ctx, &key))
	other := c.Create(factories.User)
	second, err := vault.Generate(other.ID, "other")
	must(t, err)
	must(t, model.Create(ctx, &second))
	c.PostJSON("/backups", nil).AssertUnauthorized()
	c.ActingAs(&u).PostJSON("/backups", map[string]int64{"user_id": other.ID}).AssertRedirect("/")
	b, err := model.Query[models.Backup]().First(ctx)
	must(t, err)
	if b.Status != "completed" || b.UserID != u.ID {
		t.Fatal("unexpected backup owner or state")
	}
	disk := storage.Use("s3")
	raw, err := disk.Get(ctx, b.ObjectKey)
	must(t, err)
	if bytes.Contains(raw, []byte("PRIVATE KEY")) || bytes.Contains(raw, []byte(u.Email)) || bytes.Contains(raw, []byte(key.Fingerprint)) {
		t.Fatal("unencrypted backup")
	}
	if _, err = actions.Preview(ctx, b.ObjectKey, other); err == nil {
		t.Fatal("accepted different owner")
	}
	fresh := vaultClient(t, recovery)
	dest := fresh.Context()
	fresh.Create(factories.User)
	target := fresh.Create(factories.User, func(m *models.User) { m.Email = u.Email })
	must(t, disk.Put(dest, b.ObjectKey, raw))
	plan, err := actions.Preview(dest, b.ObjectKey, target)
	must(t, err)
	if plan.Count() != 1 {
		t.Fatal("unexpected archive contents")
	}
	fresh.AssertDatabaseCount("ssh_keys", 0)
	must(t, plan.Apply(dest))
	restored, err := models.KeysFor(target.ID).First(dest)
	must(t, err)
	got, err := services.From(dest).Vault.Download(restored)
	must(t, err)
	original, err := vault.Download(key)
	must(t, err)
	if restored.Fingerprint != key.Fingerprint || restored.KeyVersion == key.KeyVersion || !bytes.Equal(original, got) {
		t.Fatal("incorrect restore")
	}
	plan, err = actions.Preview(dest, b.ObjectKey, target)
	must(t, err)
	if plan.Skipped != 1 || plan.Count() != 0 {
		t.Fatal("duplicate restore")
	}
	must(t, model.Delete(dest, &restored))
	conflict, err := services.From(dest).Vault.Generate(target.ID, key.Name)
	must(t, err)
	must(t, model.Create(dest, &conflict))
	if _, err = actions.Preview(dest, b.ObjectKey, target); err == nil {
		t.Fatal("accepted name conflict")
	}
	fresh.AssertDatabaseCount("ssh_keys", 1)
	wrong := vaultClient(t, secret())
	must(t, disk.Put(wrong.Context(), b.ObjectKey, raw))
	if _, err = actions.Preview(wrong.Context(), b.ObjectKey, target); err == nil {
		t.Fatal("accepted wrong recovery key")
	}
	raw[len(raw)/2] ^= 1
	must(t, disk.Put(ctx, b.ObjectKey, raw))
	if _, err = actions.Preview(ctx, b.ObjectKey, u); err == nil {
		t.Fatal("accepted corrupt archive")
	}
}

func TestDailyAndRetention(t *testing.T) {
	c := vaultClient(t, secret())
	u := c.Create(factories.User)
	ctx := c.Context()
	must(t, jobs.Daily(ctx))
	first, err := model.Query[models.Backup]().First(ctx)
	must(t, err)
	c.Travel(31 * 24 * time.Hour)
	must(t, jobs.Prune(ctx, u.ID))
	c.Disk("s3").AssertExists(first.ObjectKey)
	must(t, jobs.Daily(ctx))
	c.Disk("s3").AssertMissing(first.ObjectKey)
	c.AssertDatabaseCount("backups", 1)
}

func TestBackupRetry(t *testing.T) {
	c := vaultClient(t, secret())
	u := c.Create(factories.User)
	ctx := c.Context()
	b := models.Backup{UserID: u.ID, ObjectKey: "backups/v1/retry.enc", Status: "pending"}
	must(t, model.Create(ctx, &b))
	job := jobs.Backup{BackupID: b.ID}
	disk := storage.Use("s3")
	must(t, disk.Put(ctx, "backups", []byte("blocked")))
	if err := job.Handle(ctx); err == nil {
		t.Fatal("expected upload failure")
	}
	must(t, job.Failed(ctx, nil))
	c.AssertDatabaseHas("backups", map[string]any{"status": "failed"})
	must(t, disk.Delete(ctx, "backups"))
	must(t, job.Handle(ctx))
	c.AssertDatabaseHas("backups", map[string]any{"status": "completed"})
	c.AssertDatabaseCount("backups", 1)
	c.Disk("s3").AssertExists(b.ObjectKey)
}

func TestSQLiteWorker(t *testing.T) {
	c := tests.New(t, laraveltest.Queue("database"), laraveltest.FakeDisk("s3"), laraveltest.Env(map[string]string{
		"VAULT_KEYS":            secret(),
		"RECOVERY_KEYS":         secret(),
		"AWS_BUCKET":            "test",
		"AWS_ENDPOINT":          "https://storage.invalid",
		"AWS_ACCESS_KEY_ID":     "test",
		"AWS_SECRET_ACCESS_KEY": secret(),
		"SESSION_DRIVER":        "database",
		"CACHE_STORE":           "database",
	}))
	user := c.Create(factories.User, func(u *models.User) { u.Email = "worker@example.org" })
	c.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertRedirect("/")
	c.Post("/keys", url.Values{"name": {"worker"}}).AssertOK()
	c.Post("/backups", nil).AssertRedirect("/")
	c.AssertDatabaseCount("jobs", 1)
	c.AssertDatabaseHas("backups", map[string]any{"status": "pending"})
	c.Command("queue:work --stop-when-empty").AssertSuccessful()
	c.AssertDatabaseEmpty("jobs")
	c.AssertDatabaseHas("backups", map[string]any{"status": "completed"})
	c.Post("/logout", nil).AssertRedirect("/login")
	c.Get("/").AssertRedirect("/login")
}

func TestRestoreRollsBackOnConflictAfterPreview(t *testing.T) {
	c := vaultClient(t, secret())
	ctx := c.Context()
	user := c.Create(factories.User)
	vault := services.From(ctx).Vault
	for _, name := range []string{"first", "second"} {
		key, err := vault.Generate(user.ID, name)
		must(t, err)
		must(t, model.Create(ctx, &key))
	}
	must(t, jobs.StartBackup(ctx, user.ID))
	b, err := model.Query[models.Backup]().First(ctx)
	must(t, err)
	_, err = models.KeysFor(user.ID).Delete(ctx)
	must(t, err)
	plan, err := actions.Preview(ctx, b.ObjectKey, user)
	must(t, err)
	if plan.Count() != 2 {
		t.Fatal("expected two keys to restore")
	}
	conflict, err := vault.Generate(user.ID, "second")
	must(t, err)
	must(t, model.Create(ctx, &conflict))
	if err := plan.Apply(ctx); err == nil {
		t.Fatal("expected a conflict")
	}
	c.AssertDatabaseCount("ssh_keys", 1)
	c.AssertDatabaseHas("ssh_keys", map[string]any{"fingerprint": conflict.Fingerprint})
}
