package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/services"
)

const Prefix = "backups/v1/"

type archive struct {
	Version int
	Owner   string
	Created time.Time
	Keys    []entry
}

type entry struct {
	Name, PublicKey, Fingerprint string
	Private                      []byte
}

func Upload(ctx context.Context, b models.Backup) error {
	if !services.From(ctx).R2Configured {
		return errors.New("R2 unavailable")
	}
	user, err := model.Query[models.User]().Find(ctx, b.UserID)
	if err != nil {
		return err
	}
	keys, err := models.KeysFor(user.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	s := services.From(ctx)
	snapshot := archive{Version: 1, Owner: user.ArchiveOwner(), Created: date.Now(ctx)}
	for _, key := range keys {
		private, err := s.Vault.Download(key)
		if err != nil {
			return err
		}
		snapshot.Keys = append(snapshot.Keys, entry{key.Name, key.PublicKey, key.Fingerprint, private})
	}
	plain, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	version, ciphertext, err := s.Recovery.Seal(plain, b.ObjectKey)
	if err != nil {
		return err
	}
	data := []byte(version + "." + ciphertext)
	disk := storage.Use("s3")
	if err = disk.Put(ctx, b.ObjectKey, data); err != nil {
		return errors.New("archive upload failed")
	}
	check, err := disk.Get(ctx, b.ObjectKey)
	if err != nil || !bytes.Equal(check, data) {
		return errors.New("archive verification failed")
	}
	_, err = readArchive(ctx, b.ObjectKey, check)
	return err
}

func readArchive(ctx context.Context, path string, data []byte) (archive, error) {
	var a archive
	version, ciphertext, ok := strings.Cut(string(data), ".")
	if !ok {
		return a, services.ErrLocked
	}
	raw, err := services.From(ctx).Recovery.Open(version, ciphertext, path)
	if err != nil || json.Unmarshal(raw, &a) != nil || a.Version != 1 || a.Owner == "" || a.Created.IsZero() {
		return archive{}, services.ErrLocked
	}
	return a, nil
}

type RestorePlan struct {
	Owner     string
	Created   time.Time
	Skipped   int
	additions []models.SSHKey
}

func (p RestorePlan) Count() int { return len(p.additions) }

func Preview(ctx context.Context, path string, user models.User) (RestorePlan, error) {
	var plan RestorePlan
	if !strings.HasPrefix(path, Prefix) || strings.ContainsAny(strings.TrimPrefix(path, Prefix), "/\\") || !strings.HasSuffix(path, ".enc") {
		return plan, errors.New("invalid archive path")
	}
	data, err := storage.Use("s3").Get(ctx, path)
	if err != nil {
		return plan, errors.New("cannot read archive")
	}
	a, err := readArchive(ctx, path, data)
	if err != nil {
		return plan, err
	}
	if a.Owner != user.ArchiveOwner() {
		return plan, errors.New("archive belongs to another account")
	}
	plan.Owner, plan.Created = a.Owner, a.Created
	current, err := models.KeysFor(user.ID).Get(ctx)
	if err != nil {
		return plan, err
	}
	names, fingerprints := map[string]bool{}, map[string]bool{}
	for _, k := range current {
		names[k.Name] = true
		fingerprints[k.Fingerprint] = true
	}
	for _, e := range a.Keys {
		key, err := services.From(ctx).Vault.Import(user.ID, e.Name, e.Private, models.KeyComment(e.PublicKey))
		if err != nil || key.Fingerprint != e.Fingerprint || key.PublicKey != e.PublicKey || strings.TrimSpace(e.Name) == "" || utf8.RuneCountInString(e.Name) > 100 {
			return RestorePlan{}, services.ErrLocked
		}
		if fingerprints[e.Fingerprint] {
			plan.Skipped++
			continue
		}
		if names[e.Name] {
			return RestorePlan{}, fmt.Errorf("name already in use: %q", e.Name)
		}
		names[e.Name], fingerprints[e.Fingerprint] = true, true
		plan.additions = append(plan.additions, key)
	}
	return plan, nil
}

func (p RestorePlan) Apply(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, key := range p.additions {
			if err := model.Create(ctx, &key); err != nil {
				return err
			}
		}
		return nil
	})
}
