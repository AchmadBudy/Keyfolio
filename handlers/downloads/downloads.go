package downloads

import (
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/keys"
	"app/services"
)

type Confirmation struct {
	Password     string `json:"password"`
	Protect      bool   `json:"protect"`
	Passphrase   string `json:"passphrase"`
	Confirmation string `json:"passphrase_confirmation"`
}

func (f *Confirmation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Store(r *web.Request) *web.Response {
	key, err := keys.Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Protect || f.Passphrase != "" || f.Confirmation != "" {
		if strings.TrimSpace(f.Passphrase) == "" || len(f.Passphrase) > 1024 || strings.ContainsAny(f.Passphrase, "\x00\r\n") {
			return web.Invalid("passphrase", "Enter a non-empty single-line passphrase up to 1024 bytes.")
		}
		if f.Passphrase != f.Confirmation {
			return web.Invalid("passphrase_confirmation", "Passphrases must match.")
		}
	}
	data, err := services.From(r).Vault.Export(key, f.Passphrase)
	if err != nil {
		return web.Abort(503)
	}
	return web.Text(string(data)).WithHeader("Content-Type", "application/octet-stream").WithHeader("Content-Disposition", fmt.Sprintf("attachment; filename=id_%s_%d", key.Algorithm(), key.ID)).WithHeader("Cache-Control", "no-store")
}
