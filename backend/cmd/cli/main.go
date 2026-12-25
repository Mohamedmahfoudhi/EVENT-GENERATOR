// Command cli runs migrations and administrative tasks.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/users"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/database"
)

const usage = `Usage:
  cli migrate up             apply pending migrations
  cli migrate down [steps]   roll back migrations, 1 by default
  cli migrate version        show the current version
  cli superadmin grant EMAIL
  cli superadmin revoke EMAIL`

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) < 2 {
		return errors.New(usage)
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	switch args[0] + " " + args[1] {
	case "migrate up":
		if err := database.MigrateUp(url); err != nil {
			return err
		}
		return printVersion(url)
	case "migrate down":
		steps := 1
		if len(args) > 2 {
			n, err := strconv.Atoi(args[2])
			if err != nil || n < 1 {
				return errors.New("steps must be a positive number")
			}
			steps = n
		}
		if err := database.MigrateSteps(url, -steps); err != nil {
			return err
		}
		return printVersion(url)
	case "migrate version":
		return printVersion(url)
	case "superadmin grant", "superadmin revoke":
		if len(args) != 3 {
			return errors.New(usage)
		}
		return setSuperAdmin(ctx, url, args[2], args[1] == "grant")
	}
	return errors.New(usage)
}

func printVersion(url string) error {
	v, dirty, err := database.MigrationVersion(url)
	if err != nil {
		return err
	}
	fmt.Printf("Schema version %d (dirty: %t)\n", v, dirty)
	return nil
}

func setSuperAdmin(ctx context.Context, url, email string, grant bool) error {
	db, err := database.Open(ctx, config.Database{URL: url, MaxOpenConns: 1, MaxIdleConns: 1}, slog.Default())
	if err != nil {
		return err
	}
	repo, recorder := users.NewRepository(db), audit.NewRecorder(db)
	u, err := repo.ByEmail(ctx, users.NormalizeEmail(email))
	if errors.Is(err, database.ErrNotFound) {
		return errors.New("no account uses this address: register it in the application first")
	}
	if err != nil {
		return err
	}
	if grant && !u.Verified() {
		return errors.New("this account has not confirmed its email address yet")
	}
	err = database.NewTxManager(db).WithinTx(ctx, func(ctx context.Context) error {
		if err := repo.SetSuperAdmin(ctx, u.ID, grant); err != nil {
			return err
		}
		return recorder.Record(ctx, audit.Entry{Action: "user.super_admin_changed", TargetType: "user", TargetID: u.ID,
			Metadata: map[string]any{"granted": grant, "via": "cli"}})
	})
	if err != nil {
		return err
	}
	fmt.Printf("Super Admin for %s: %t\n", u.Email, grant)
	return nil
}
