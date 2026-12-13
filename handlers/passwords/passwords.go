package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword), rule.Field(&f.Password, rule.Required, rule.Min(12), hash.Password, rule.Confirmed))
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err = auth.UpdatePassword(r, f.Password); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/profile")
}
