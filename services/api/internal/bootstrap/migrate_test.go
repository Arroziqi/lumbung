package bootstrap

import (
	"testing"

	"lumbung/services/api/internal/platform/database/dbtest"
)

// All schemas migrate cleanly on a fresh database (integration; ADR-0017).
func TestMigrationsApplyOnFreshDatabase(t *testing.T) {
	sets := MigrationSets()
	pool := dbtest.New(t, sets[1:]...) // dbtest adds the platform set itself
	var n int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM information_schema.schemata WHERE schema_name = ANY($1)`,
		[]string{"platform", "identity"}).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("schemas created = %d; want 2", n)
	}
}
