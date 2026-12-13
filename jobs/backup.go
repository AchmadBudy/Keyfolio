package jobs

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
	"app/services"
)

type Backup struct {
	BackupID int64 `json:"backup_id"`
}

func StartBackup(ctx context.Context, owner int64) error {
	b := models.Backup{UserID: owner, Status: "pending", ObjectKey: actions.Prefix + uuid.NewString() + ".enc"}
	if err := model.Create(ctx, &b); err != nil {
		return err
	}
	job := Backup{b.ID}
	if _, err := queue.Dispatch(ctx, job); err != nil {
		return errors.Join(err, job.Failed(ctx, err))
	}
	return nil
}

func (Backup) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j Backup) Handle(ctx context.Context) error {
	b, err := model.Query[models.Backup]().Find(ctx, j.BackupID)
	if err != nil || b.Status == "completed" {
		return err
	}
	if err := actions.Upload(ctx, b); err != nil {
		return err
	}
	now := date.Now(ctx)
	b.Status, b.CompletedAt, b.ErrorCode = "completed", &now, ""
	return model.Save(ctx, &b)
}

func (j Backup) Failed(ctx context.Context, _ error) error {
	b, err := model.Query[models.Backup]().Find(ctx, j.BackupID)
	if err != nil || b.Status == "completed" {
		return err
	}
	b.Status, b.ErrorCode = "failed", "backup_failed"
	return model.Save(ctx, &b)
}

func Daily(ctx context.Context) error {
	s := services.From(ctx)
	if !s.R2Configured {
		return nil
	}
	if !s.Vault.Ready() || !s.Recovery.Ready() {
		return services.ErrLocked
	}
	users, err := model.Query[models.User]().Get(ctx)
	if err != nil {
		return err
	}
	var failures []error
	for _, u := range users {
		if err := StartBackup(ctx, u.ID); err != nil {
			failures = append(failures, err)
			continue
		}
		if err := Prune(ctx, u.ID); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func Prune(ctx context.Context, owner int64) error {
	records, err := model.Query[models.Backup]().Where("user_id", "=", owner).Where("status", "=", "completed").OrderByDesc("completed_at").OrderByDesc("id").Get(ctx)
	if err != nil {
		return err
	}
	cutoff := date.Now(ctx).AddDate(0, 0, -30)
	for i, b := range records {
		if i == 0 || b.CompletedAt == nil || !b.CompletedAt.Before(cutoff) {
			continue
		}
		if err := storage.Use("s3").Delete(ctx, b.ObjectKey); err != nil {
			return errors.New("archive cleanup failed")
		}
		if err := model.Delete(ctx, &b); err != nil {
			return err
		}
	}
	return nil
}
