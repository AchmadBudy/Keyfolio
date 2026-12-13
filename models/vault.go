package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type SSHKey struct {
	ID                   int64     `json:"id"`
	UserID               int64     `json:"-"`
	Name                 string    `json:"name"`
	PublicKey            string    `json:"publicKey"`
	Fingerprint          string    `json:"fingerprint"`
	PrivateKeyCiphertext string    `json:"-"`
	KeyVersion           string    `json:"-"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"-"`
}

func (SSHKey) TableName() string { return "ssh_keys" }

func KeyComment(publicKey string) string {
	parts := strings.SplitN(publicKey, " ", 3)
	if len(parts) == 3 {
		return parts[2]
	}
	return ""
}

func (key SSHKey) Algorithm() string {
	kind, _, _ := strings.Cut(key.PublicKey, " ")
	switch kind {
	case "ssh-rsa":
		return "rsa4096"
	case "ecdsa-sha2-nistp384":
		return "ecdsa-p384"
	default:
		return "ed25519"
	}
}

func KeysFor(owner int64) *model.Builder[SSHKey] {
	return model.Query[SSHKey]().Where("user_id", "=", owner)
}

func Owns(owner int64) auth.Ability[User] {
	return func(_ context.Context, u *User) error { return auth.Allow(u.ID == owner) }
}

type Backup struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"-"`
	ObjectKey   string     `json:"-"`
	Status      string     `json:"status"`
	CompletedAt *time.Time `json:"completedAt"`
	ErrorCode   string     `json:"errorCode"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"-"`
}
