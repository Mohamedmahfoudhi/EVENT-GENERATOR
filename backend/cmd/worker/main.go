// Command worker runs background jobs.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"

	"instantevent/internal/app"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/logging"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New("worker", cfg.LogLevel)
	slog.SetDefault(log)
	db, err := database.Open(ctx, cfg.Database, log)
	if err != nil {
		return err
	}
	opts, err := redis.ParseURL(cfg.Redis.URL)
	if err != nil {
		return fmt.Errorf("REDIS_URL: %w", err)
	}
	rdb := redis.NewClient(opts)
	defer rdb.Close()
	return app.RunWorker(ctx, cfg, log, db, rdb)
}
