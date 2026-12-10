package integration

import (
	"context"
	"testing"
)

func TestMigrationsCreateEmptySchema(t *testing.T) {
	pool := setupDB(t)

	var rows int
	err := pool.QueryRow(context.Background(), "SELECT count(*) FROM schema_smoke_test").Scan(&rows)
	if err != nil {
		t.Fatalf("query migrated table: %v", err)
	}
	if rows != 0 {
		t.Errorf("rows = %d, want 0", rows)
	}
}
