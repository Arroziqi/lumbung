package database_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"lumbung/services/api/internal/platform/database"
)

// Integration test (ADR-0017): needs TEST_DATABASE_URL, otherwise skipped.
func TestUnitOfWork(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	ctx := context.Background()
	pool, err := database.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	uow := database.NewUnitOfWork(pool)

	var after []string
	err = uow.Do(ctx, func(ctx context.Context) error {
		if !database.InTx(ctx) {
			t.Fatal("expected tx in ctx")
		}
		database.AfterCommit(ctx, func(context.Context) { after = append(after, "committed") })
		_, err := uow.Q(ctx).Exec(ctx, `SELECT 1`)
		return err
	})
	if err != nil || len(after) != 1 {
		t.Fatalf("commit path: err=%v after=%v", err, after)
	}

	after = nil
	boom := errors.New("boom")
	err = uow.Do(ctx, func(ctx context.Context) error {
		database.AfterCommit(ctx, func(context.Context) { after = append(after, "should not run") })
		return boom
	})
	if !errors.Is(err, boom) || len(after) != 0 {
		t.Fatalf("rollback path: err=%v after=%v", err, after)
	}
}
