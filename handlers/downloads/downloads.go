package downloads

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/keys"
	"app/services"
)

type Confirmation struct {
	Password string `json:"password"`
}

func (f *Confirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Store(r *web.Request) *web.Response {
	key, err := keys.Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err = r.Validate[Confirmation](); err != nil {
		return web.Fail(err)
	}
	data, err := services.From(r).Vault.Download(key)
	if err != nil {
		return web.Abort(503)
	}
	return web.Text(string(data)).WithHeader("Content-Type", "application/octet-stream").WithHeader("Content-Disposition", fmt.Sprintf("attachment; filename=id_ed25519_%d", key.ID)).WithHeader("Cache-Control", "no-store")
}
