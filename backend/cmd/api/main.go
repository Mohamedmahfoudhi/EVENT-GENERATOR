// Command api serves the REST API.
//
//	@title						Instant Event API
//	@version					1.0
//	@description				Conventions and error codes are described in docs/api-conventions.md.
//	@BasePath					/api/v1
//	@accept						json
//	@produce					json
//	@securityDefinitions.apikey	Session
//	@in							cookie
//	@name						ie_session
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"

	"instantevent/internal/app"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/logging"
	"instantevent/internal/platform/metrics"
	"instantevent/internal/platform/storage"
)

func main() {
	time.Local = time.UTC // dates in answers do not depend on the machine
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New("api", cfg.LogLevel)
	slog.SetDefault(log)
	gin.SetMode(gin.ReleaseMode)

	db, err := database.Open(ctx, cfg.Database, log)
	if err != nil {
		return err
	}
	redisOpts, err := redis.ParseURL(cfg.Redis.URL)
	if err != nil {
		return fmt.Errorf("REDIS_URL: %w", err)
	}
	rdb := redis.NewClient(redisOpts)
	defer rdb.Close()
	queue := asynq.NewClientFromRedisClient(rdb)

	files, err := storage.NewS3(cfg.Storage)
	if err != nil {
		return err
	}
	if err := files.EnsureBucket(ctx); err != nil {
		return err
	}

	pool, err := db.DB()
	if err != nil {
		return err
	}
	numbers := metrics.New(pool)
	numbers.Serve(ctx, cfg.HTTP.MetricsAddr)

	a, err := app.New(app.Deps{Config: cfg, Log: log, DB: db, Redis: rdb, Storage: files,
		Mail: notifications.NewAsynqDispatcher(queue), Nudge: notifications.NudgeWorker(queue), Metrics: numbers, KeyPrefix: "ie"})
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: cfg.HTTP.Addr, Handler: a.Router, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 2 * time.Minute}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("api started", "addr", cfg.HTTP.Addr, "env", cfg.Env)

	select {
	case err := <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Info("api stopping")
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
