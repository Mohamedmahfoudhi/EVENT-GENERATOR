package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"instantevent/internal/modules/auth"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/mailer"
)

const taskPurge = "maintenance:purge_expired"

// RunWorker processes background jobs until the context ends.
func RunWorker(ctx context.Context, cfg config.Config, log *slog.Logger, db *gorm.DB, rdb redis.UniversalClient) error {
	renderer, err := notifications.NewRenderer(cfg.AppURL)
	if err != nil {
		return err
	}
	smtp, err := mailer.NewSMTP(cfg.Mail)
	if err != nil {
		return err
	}
	repo := auth.NewRepository(db)

	mux := asynq.NewServeMux()
	mux.Handle(notifications.TaskSendEmail, notifications.NewEmailHandler(renderer, smtp))
	mux.HandleFunc(taskPurge, func(ctx context.Context, _ *asynq.Task) error {
		now := time.Now().UTC()
		n, err := repo.Purge(ctx, now, now.Add(-cfg.Session.IdleTTL))
		if err == nil {
			log.InfoContext(ctx, "expired sessions and tokens purged", "rows", n)
		}
		return err
	})

	server := asynq.NewServerFromRedisClient(rdb, asynq.Config{
		Concurrency: 10,
		LogLevel:    asynq.WarnLevel,
		ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, t *asynq.Task, err error) {
			log.ErrorContext(ctx, "job failed", "type", t.Type(), "error", err)
		}),
	})
	scheduler := asynq.NewSchedulerFromRedisClient(rdb, &asynq.SchedulerOpts{Location: time.UTC, LogLevel: asynq.WarnLevel})
	// Unique keeps the job single when several workers run.
	if _, err := scheduler.Register("0 2 * * *", asynq.NewTask(taskPurge, nil), asynq.Unique(time.Hour)); err != nil {
		return fmt.Errorf("schedule purge: %w", err)
	}

	if err := server.Start(mux); err != nil {
		return fmt.Errorf("start worker: %w", err)
	}
	defer server.Shutdown()
	if err := scheduler.Start(); err != nil {
		return fmt.Errorf("start scheduler: %w", err)
	}
	defer scheduler.Shutdown()
	log.Info("worker started")
	<-ctx.Done()
	log.Info("worker stopping")
	return nil
}
