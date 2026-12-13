package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Input struct {
	Name            string `json:"name"`
	Email           string `json:"email" transform:"lowercase"`
	CurrentPassword string `json:"current_password"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(254)),
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
	)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	return inertia.Render("Profile", inertia.Props{"displayName": user.Name, "email": user.Email, "archiveEmail": user.ArchiveOwner()}).WithHeader("Cache-Control", "no-store")
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	changes := db.Values{"name": f.Name}
	if f.Email != user.Email {
		taken, err := models.ArchiveEmailTaken(r, f.Email, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("email", "This address is unavailable.")
		}
		if user.ArchiveEmail == nil {
			changes["archive_email"] = user.Email
		}
		changes["email"] = f.Email
		changes["email_verified_at"] = nil
	}
	if err := model.Update(r, user, changes); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "This address is unavailable.")
		}
		return web.Fail(err)
	}
	return web.Redirect("/profile")
}
