package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"
	"regexp"

	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx" for goose
	"github.com/pressly/goose/v3"
	goosedb "github.com/pressly/goose/v3/database"
)

// MigrationSet is one schema's migrations (ADR-0005): the schema is created if missing
// and versions are tracked in <schema>.schema_migrations.
type MigrationSet struct {
	Schema string
	FS     fs.FS // directory containing NNNN_name.sql goose files
}

var identRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

// Migrate applies all pending migrations of each set, in the given order.
func Migrate(ctx context.Context, url string, sets []MigrationSet, log *slog.Logger) error {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()
	for _, set := range sets {
		if !identRe.MatchString(set.Schema) {
			return fmt.Errorf("invalid schema name %q", set.Schema)
		}
		if _, err := db.ExecContext(ctx, "CREATE SCHEMA IF NOT EXISTS "+set.Schema); err != nil {
			return fmt.Errorf("create schema %s: %w", set.Schema, err)
		}
		store, err := goosedb.NewStore(goosedb.DialectPostgres, set.Schema+".schema_migrations")
		if err != nil {
			return err
		}
		p, err := goose.NewProvider(goose.DialectCustom, db, set.FS, goose.WithStore(store))
		if err != nil {
			return fmt.Errorf("migrations %s: %w", set.Schema, err)
		}
		res, err := p.Up(ctx)
		if err != nil {
			return fmt.Errorf("migrate %s: %w", set.Schema, err)
		}
		for _, r := range res {
			log.Info("migration applied", "schema", set.Schema, "version", r.Source.Version, "file", r.Source.Path)
		}
	}
	return nil
}
