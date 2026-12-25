package database_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"instantevent/internal/platform/database"
	"instantevent/internal/testutil"
)

func TestMigrationsAreReversible(t *testing.T) {
	t.Parallel()
	dsn := testutil.EmptyDatabase(t)
	if err := database.MigrateUp(dsn); err != nil {
		t.Fatal(err)
	}
	if err := database.MigrateUp(dsn); err != nil {
		t.Fatalf("a second run must do nothing: %v", err)
	}
	latest, dirty, err := database.MigrationVersion(dsn)
	if err != nil || dirty || latest == 0 {
		t.Fatalf("version %d, dirty %t, err %v", latest, dirty, err)
	}
	if err := database.MigrateSteps(dsn, -int(latest)); err != nil {
		t.Fatalf("roll back: %v", err)
	}
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	var left int
	err = conn.QueryRow(context.Background(), `SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name <> 'schema_migrations'`).Scan(&left)
	if err != nil || left != 0 {
		t.Fatalf("%d tables left after rollback, err %v", left, err)
	}
	if err := database.MigrateUp(dsn); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
}
