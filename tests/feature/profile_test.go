package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestProfileAndRecoveryIdentity(t *testing.T) {
	c := vaultClient(t, secret())
	ctx := c.Context()
	original := "original@example.org"
	user := c.Create(factories.User, func(u *models.User) { u.Email = original })
	other := c.Create(factories.User, func(u *models.User) { u.Email = "other@example.org" })
	c.Get("/profile").AssertRedirect("/login")
	c.PatchJSON("/profile", nil).AssertUnauthorized()
	c.PutJSON("/profile/password", nil).AssertUnauthorized()
	mine := c.ActingAs(&user)
	mine.Get("/profile").AssertOK().AssertInertia("Profile").AssertProp("email", original)
	mine.PostJSON("/keys", map[string]string{"name": "original"}).AssertOK()
	must(t, jobs.StartBackup(ctx, user.ID))
	b, err := model.Query[models.Backup]().First(ctx)
	must(t, err)
	form := map[string]string{"name": "New name", "email": other.Email, "current_password": "password"}
	mine.PatchJSON("/profile", form).AssertInvalid("email")
	form["email"] = "New@example.org"
	form["current_password"] = "wrong"
	mine.PatchJSON("/profile", form).AssertInvalid("current_password")
	form["current_password"] = "password"
	mine.PatchJSON("/profile", form).AssertRedirect("/profile")
	updated, err := model.Query[models.User]().Find(ctx, user.ID)
	must(t, err)
	if updated.Name != "New name" || updated.Email != "new@example.org" || updated.ArchiveOwner() != original || updated.EmailVerifiedAt != nil {
		t.Fatal("incorrect profile state")
	}
	form["email"] = original
	c.ActingAs(&other).PatchJSON("/profile", form).AssertInvalid("email")
	if _, err = actions.Preview(ctx, b.ObjectKey, updated); err != nil {
		t.Fatal(err)
	}
	if _, err = actions.Preview(ctx, b.ObjectKey, other); err == nil {
		t.Fatal("other user accepted")
	}
	must(t, jobs.StartBackup(ctx, user.ID))
	latest, err := model.Query[models.Backup]().OrderByDesc("id").First(ctx)
	must(t, err)
	if _, err = actions.Preview(ctx, latest.ObjectKey, user); err != nil {
		t.Fatal("backup identity changed")
	}
	c.Post("/login", url.Values{"email": {updated.Email}, "password": {"password"}}).AssertRedirect("/profile")
}

func TestChangeAccountPassword(t *testing.T) {
	c := vaultClient(t, secret())
	u := c.Create(factories.User, func(u *models.User) { u.Email = "profile@example.org" })
	login := url.Values{"email": {u.Email}, "password": {"password"}}
	c.Post("/login", login).AssertRedirect("/")
	next := secret()
	form := map[string]string{"current_password": "wrong", "password": next, "password_confirmation": next}
	c.PutJSON("/profile/password", form).AssertInvalid("current_password")
	form["current_password"] = "password"
	form["password_confirmation"] = "mismatch"
	c.PutJSON("/profile/password", form).AssertInvalid("password")
	form["password_confirmation"] = next
	c.PutJSON("/profile/password", form).AssertRedirect("/profile")
	c.Get("/profile").AssertOK()
	c.Post("/logout", nil)
	c.Post("/login", login).AssertInvalid("email")
	login.Set("password", next)
	c.Post("/login", login).AssertRedirect("/")
}
