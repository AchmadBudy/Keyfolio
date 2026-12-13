package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Vault, Recovery Keyring
	R2Configured    bool
}

func New(env *config.Env, app *laravel.App) Services {
	vault := newKeyring(env.String("VAULT_KEYS", ""))
	recovery := newKeyring(env.String("RECOVERY_KEYS", ""))
	for id := range vault.keys {
		if recovery.keys[id] != nil {
			recovery = Keyring{}
			break
		}
	}
	return Services{
		Vault:    vault,
		Recovery: recovery,
		R2Configured: env.String("AWS_BUCKET", "") != "" && env.String("AWS_ENDPOINT", "") != "" &&
			env.String("AWS_ACCESS_KEY_ID", "") != "" && env.String("AWS_SECRET_ACCESS_KEY", "") != "",
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
