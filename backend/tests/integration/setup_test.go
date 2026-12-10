package integration

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mutaremalcolm/pavos_invoice_app/backend/internal/platform"
)

const testDatabaseName = "pavos_invoice_test"

// setupDB returns a pool connected to a freshly migrated test database
// and empties the database again when the test finishes.
// All tests share one database, so do not call t.Parallel.
func setupDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("TEST_DATABASE_URL is not set; see backend/docs/testing.md")
	}
	pool, err := platform.NewDBPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(pool.Close) // cleanups run last-in, first-out

	// reset deletes everything, so first make sure this is not the development database.
	var name string
	if err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&name); err != nil {
		t.Fatalf("read database name: %v", err)
	}
	if name != testDatabaseName {
		t.Fatalf("refusing to run against %q: TEST_DATABASE_URL must point to %q", name, testDatabaseName)
	}

	reset(t, pool) // clears leftovers from an interrupted run
	t.Cleanup(func() { reset(t, pool) })
	migrate(t, pool)

	return pool
}

func reset(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatalf("reset test database: %v", err)
	}
}

// migrate runs the "Up" section of every Goose migration, in filename order.
// It does not support "-- +goose NO TRANSACTION" migrations.
func migrate(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	files, err := filepath.Glob("../../migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("no migrations found (err: %v)", err)
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read migration: %v", err)
		}
		up, _, _ := strings.Cut(string(content), "-- +goose Down")
		if _, err := pool.Exec(context.Background(), up); err != nil {
			t.Fatalf("apply %s: %v", filepath.Base(file), err)
		}
	}
}
