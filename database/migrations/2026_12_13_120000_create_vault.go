package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVault(ctx context.Context) error {
	if err := schema.Create(ctx, "ssh_keys", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained()
		t.String("name")
		t.Text("public_key")
		t.String("fingerprint")
		t.Text("private_key_ciphertext")
		t.String("key_version")
		t.Timestamps()
		t.Unique("user_id", "name")
		t.Unique("user_id", "fingerprint")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "backups", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("user_id").Constrained()
		t.String("object_key").Unique()
		t.String("status")
		t.Timestamp("completed_at").Nullable()
		t.String("error_code")
		t.Timestamps()
		t.Index("user_id", "status")
	})
}
