package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	ArchiveEmail    *string    `json:"-"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// The first login address also identifies archives written before profile editing existed.
func (u User) ArchiveOwner() string {
	if u.ArchiveEmail != nil {
		return *u.ArchiveEmail
	}
	return u.Email
}

func ArchiveEmailTaken(ctx context.Context, email string, exceptID int64) (bool, error) {
	return model.Query[User]().Where("archive_email", "=", email).Where("id", "!=", exceptID).Exists(ctx)
}
