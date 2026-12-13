package keys

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Input struct {
	Name string `json:"name"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

type NewKey struct {
	Name      string `json:"name"`
	Algorithm string `json:"algorithm"`
	Comment   string `json:"comment"`
}

func (f *NewKey) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)), rule.Field(&f.Algorithm, rule.In("ed25519", "ecdsa-p384", "rsa4096")), rule.Field(&f.Comment, rule.Max(255)))
}

func Owned(r *web.Request) (models.SSHKey, error) {
	key, err := models.KeysFor(models.CurrentUser(r).ID).Find(r, r.PathValue("key"))
	if err != nil {
		return key, err
	}
	return key, auth.Authorize(r, models.Owns(key.UserID))
}

func Index(r *web.Request) *web.Response { return page(r, 0) }

func Show(r *web.Request) *web.Response {
	key, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	return page(r, key.ID)
}

func page(r *web.Request, selected int64) *web.Response {
	user := models.CurrentUser(r)
	keys, err := models.KeysFor(user.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	backups, err := model.Query[models.Backup]().Where("user_id", "=", user.ID).OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	s := services.From(r)
	return inertia.Render("Vault", inertia.Props{
		"email":     user.Email,
		"keys":      keys,
		"selected":  selected,
		"backups":   backups,
		"ready":     s.Vault.Ready(),
		"connected": s.R2Configured && s.Recovery.Ready(),
	}).WithHeader("Cache-Control", "no-store")
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[NewKey]()
	if err != nil {
		return web.Fail(err)
	}
	if !services.ValidComment(f.Comment) {
		return web.Invalid("comment", "Use a single line without control characters.")
	}
	key, err := services.From(r).Vault.GenerateKey(models.CurrentUser(r).ID, f.Name, f.Algorithm, f.Comment)
	if err != nil {
		return web.Invalid("name", "Vault unavailable. Check VAULT_KEYS.")
	}
	return saved(model.Create(r, &key), &key)
}

func Update(r *web.Request) *web.Response {
	key, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	key.Name = f.Name
	return saved(model.Save(r, &key), &key)
}

func saved(err error, key *models.SSHKey) *web.Response {
	if db.IsUniqueViolation(err) {
		return web.Invalid("name", "You already have a key with this name.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect(fmt.Sprintf("/keys/%d", key.ID))
}

func Destroy(r *web.Request) *web.Response {
	key, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Name != key.Name {
		return web.Invalid("name", "Enter the exact key name to confirm.")
	}
	if err = model.Delete(r, &key); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}
