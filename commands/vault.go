package commands

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
	"app/services"
)

type CreateUser struct{}

func (*CreateUser) Name() string { return "vault:user" }

func (*CreateUser) Description() string { return "Create a vault account" }

func (*CreateUser) Run(ctx context.Context, c *console.Console) error {
	email, err := c.Ask(ctx, "Email", console.Required())
	if err != nil {
		return err
	}
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New("invalid email")
	}
	reserved, err := models.ArchiveEmailTaken(ctx, email, 0)
	if err != nil {
		return err
	}
	if reserved {
		return errors.New("email reserved for an existing vault")
	}
	password, err := c.Secret(ctx, "Password (12–72 bytes)", console.Required())
	if err != nil {
		return err
	}
	if len(password) < 12 || len(password) > 72 {
		return errors.New("password must be 12–72 bytes")
	}
	repeat, err := c.Secret(ctx, "Repeat password", console.Required())
	if err != nil {
		return err
	}
	if password != repeat {
		return errors.New("passwords do not match")
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	if err := model.Create(ctx, &models.User{Name: email, Email: email, Password: hashed}); err != nil {
		return errors.New("cannot create account, check email uniqueness and migrations")
	}
	c.Line("Account created.")
	return nil
}

type Restore struct{}

func (*Restore) Name() string { return "vault:restore" }

func (*Restore) Description() string { return "List R2 archives and preview a restore" }

func (*Restore) Run(ctx context.Context, c *console.Console) error {
	s := services.From(ctx)
	if !s.R2Configured || !s.Vault.Ready() || !s.Recovery.Ready() {
		return errors.New("configure R2, VAULT_KEYS and RECOVERY_KEYS")
	}
	email, err := c.Ask(ctx, "Verified account email", console.Required())
	if err != nil {
		return err
	}
	user, err := model.Query[models.User]().Where("email", "=", strings.ToLower(strings.TrimSpace(email))).First(ctx)
	if err != nil {
		return errors.New("account missing, create it with vault:user first")
	}
	found := false
	for path, err := range storage.Use("s3").Files(ctx, actions.Prefix) {
		if err != nil {
			return errors.New("cannot list R2 archives")
		}
		if strings.HasSuffix(path, ".enc") {
			found = true
			modified, err := storage.Use("s3").LastModified(ctx, path)
			if err != nil {
				c.Line(fmt.Sprintf("%q", path))
				continue
			}
			c.Line(fmt.Sprintf("%s  %q", modified.UTC().Format(time.RFC3339), path))
		}
	}
	if !found {
		return errors.New("no archives found")
	}
	path, err := c.Ask(ctx, "Archive path", console.Required())
	if err != nil {
		return err
	}
	plan, err := actions.Preview(ctx, path, user)
	if err != nil {
		return err
	}
	c.Line(fmt.Sprintf("%s • %s • %d new, %d already present", plan.Owner, plan.Created.Format(time.RFC3339), plan.Count(), plan.Skipped))
	if plan.Count() == 0 {
		return nil
	}
	ok, err := c.Confirm(ctx, "Restore these keys?", false)
	if err != nil || !ok {
		return err
	}
	if err := plan.Apply(ctx); err != nil {
		return err
	}
	c.Line("Restore complete.")
	return nil
}
