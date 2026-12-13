package backups

import (
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/services"
)

func Store(r *web.Request) *web.Response {
	s := services.From(r)
	if !s.R2Configured || !s.Recovery.Ready() || !s.Vault.Ready() {
		return web.Invalid("backup", "Configure R2 and both encryption keys first.")
	}
	if err := jobs.StartBackup(r, models.CurrentUser(r).ID); err != nil {
		return web.Invalid("backup", "Backup failed. Check the storage configuration and retry.")
	}
	return web.Redirect("/")
}
