package database

import (
	"embed"
	"io/fs"
)

//go:embed migrations/*.sql
var platformFS embed.FS

// PlatformMigrations creates shared extensions; always the first set.
func PlatformMigrations() MigrationSet {
	sub, _ := fs.Sub(platformFS, "migrations")
	return MigrationSet{Schema: "platform", FS: sub}
}
