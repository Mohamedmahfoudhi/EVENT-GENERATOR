package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/auth"
	"instantevent/internal/modules/bookings"
	"instantevent/internal/modules/events"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/modules/tickets"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/mailer"
	"instantevent/internal/platform/metrics"
	"instantevent/internal/platform/security"
	"instantevent/internal/platform/storage"
)

const (
	taskPurge          = "maintenance:purge_expired"
	taskCompleteEvents = "events:complete_ended"
	taskRemind         = "bookings:remind"
)

// WorkerDeps are the external resources of the worker.
type WorkerDeps struct {
	Config  config.Config
	Log     *slog.Logger
	DB      *gorm.DB
	Redis   redis.UniversalClient
	Storage storage.Storage
}

// RunWorker processes background jobs until the context ends.
func RunWorker(ctx context.Context, d WorkerDeps) error {
	cfg, log, db, rdb := d.Config, d.Log, d.DB, d.Redis
	renderer, err := notifications.NewRenderer(cfg.AppURL)
	if err != nil {
		return err
	}
	smtp, err := mailer.NewSMTP(cfg.Mail)
	if err != nil {
		return err
	}
	repo, eventRepo := auth.NewRepository(db), events.NewRepository(db)
	eventService := events.NewService(events.Deps{Repo: eventRepo, Orgs: organizations.NewRepository(db),
		Tx: database.NewTxManager(db), Audit: audit.NewRecorder(db), Storage: d.Storage, AppURL: cfg.AppURL})

	// The worker reads plans, but never changes them or writes to their admins.
	planService := subscriptions.NewService(subscriptions.Deps{DB: db})
	bookingService := bookings.NewService(bookings.Deps{Repo: bookings.NewRepository(db), Events: eventService,
		Tickets: tickets.NewService(db, eventService, planService), Outbox: notifications.NewOutbox(db, nil),
		Tx: database.NewTxManager(db), Audit: audit.NewRecorder(db), Signer: security.NewSigner(cfg.AppSecret)})
	deliverer := notifications.NewDeliverer(db, bookingService, renderer, smtp)

	pool, err := db.DB()
	if err != nil {
		return err
	}
	numbers := metrics.New(pool)
	numbers.WatchNotifications(db)
	numbers.Serve(ctx, cfg.HTTP.MetricsAddr)

	mux := asynq.NewServeMux()
	mux.Use(func(next asynq.Handler) asynq.Handler {
		return asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
			err := next.ProcessTask(ctx, t)
			numbers.Job(t.Type(), err)
			return err
		})
	})
	mux.HandleFunc(notifications.TaskDeliver, func(ctx context.Context, _ *asynq.Task) error {
		n, err := deliverer.Run(ctx)
		if n > 0 {
			log.InfoContext(ctx, "notifications delivered", "emails", n)
		}
		return err
	})
	mux.Handle(notifications.TaskSendEmail, notifications.NewEmailHandler(renderer, smtp))
	mux.HandleFunc(taskPurge, func(ctx context.Context, _ *asynq.Task) error {
		now := time.Now().UTC()
		n, err := repo.Purge(ctx, now, now.Add(-cfg.Session.IdleTTL))
		if err != nil {
			return err
		}
		images, err := eventService.PurgeUnusedImages(ctx)
		log.InfoContext(ctx, "expired data purged", "sessions_and_tokens", n, "images", images)
		return err
	})
	mux.HandleFunc(taskRemind, func(ctx context.Context, _ *asynq.Task) error {
		n, err := bookingService.PlanReminders(ctx)
		if n > 0 {
			log.InfoContext(ctx, "reminders planned", "emails", n)
		}
		return err
	})
	mux.HandleFunc(taskCompleteEvents, func(ctx context.Context, _ *asynq.Task) error {
		n, err := eventRepo.CompleteEnded(ctx, time.Now().UTC())
		if n > 0 {
			log.InfoContext(ctx, "ended events completed", "events", n)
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
	// Unique keeps each job single when several workers run.
	for _, job := range []struct {
		cron, task string
		unique     time.Duration
	}{
		{"0 2 * * *", taskPurge, time.Hour},
		{"* * * * *", notifications.TaskDeliver, 50 * time.Second},
		{"*/10 * * * *", taskRemind, 9 * time.Minute},
		{"*/5 * * * *", taskCompleteEvents, 4 * time.Minute},
	} {
		if _, err := scheduler.Register(job.cron, asynq.NewTask(job.task, nil), asynq.Unique(job.unique)); err != nil {
			return fmt.Errorf("schedule %s: %w", job.task, err)
		}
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
