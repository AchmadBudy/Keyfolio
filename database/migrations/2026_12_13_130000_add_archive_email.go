package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addArchiveEmail(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(t *schema.Blueprint) {
		t.String("archive_email").Nullable()
		t.Unique("archive_email")
	})
}
