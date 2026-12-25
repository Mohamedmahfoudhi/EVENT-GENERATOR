// Package app wires the modules together.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "instantevent/docs" // OpenAPI document
	"instantevent/internal/modules/admin"
	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/auth"
	"instantevent/internal/modules/bookings"
	"instantevent/internal/modules/checkin"
	"instantevent/internal/modules/events"
	"instantevent/internal/modules/files"
	"instantevent/internal/modules/members"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/reports"
	"instantevent/internal/modules/settings"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/modules/templates"
	"instantevent/internal/modules/tickets"
	"instantevent/internal/modules/users"
	"instantevent/internal/modules/website"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/metrics"
	"instantevent/internal/platform/ratelimit"
	"instantevent/internal/platform/security"
	"instantevent/internal/platform/storage"
)

const maxJSONBody = 1 << 20

var (
	generalLimit = ratelimit.Rule{Name: "general", Limit: 600, Window: time.Minute}
	// Several people often book from the same office, so this only stops scripts.
	bookingLimit = ratelimit.Rule{Name: "bookings", Limit: 60, Window: time.Minute}
	authLimit    = ratelimit.Rule{Name: "auth-ip", Limit: 60, Window: 15 * time.Minute}
)

// Deps are the external resources of the application.
type Deps struct {
	Config  config.Config
	Log     *slog.Logger
	DB      *gorm.DB
	Redis   redis.UniversalClient
	Storage storage.Storage
	Mail    notifications.Dispatcher
	// Nudge asks the worker to deliver the notifications of bookings now. Without it they wait up to a minute.
	Nudge func(ctx context.Context) error
	// Metrics is optional.
	Metrics *metrics.Metrics
	// KeyPrefix separates Redis keys. Tests use a random one.
	KeyPrefix string
}

type App struct {
	Router   *gin.Engine
	Events   *events.Service
	Bookings *bookings.Service
}

func New(d Deps) (*App, error) {
	limiter := ratelimit.New(d.Redis, d.KeyPrefix)
	tx := database.NewTxManager(d.DB)
	recorder := audit.NewRecorder(d.DB)
	userRepo, orgRepo := users.NewRepository(d.DB), organizations.NewRepository(d.DB)
	roleRepo, memberRepo := rbac.NewRepository(d.DB), members.NewRepository(d.DB)

	settingsService := settings.NewService(d.DB, tx, recorder)
	planService := subscriptions.NewService(subscriptions.Deps{DB: d.DB, Tx: tx, Audit: recorder, Orgs: orgRepo, Mail: d.Mail, Settings: settingsService})
	memberService := members.NewService(members.Deps{Repo: memberRepo, Orgs: orgRepo, Roles: roleRepo, Plans: planService, Users: userRepo,
		Tx: tx, Audit: recorder, Mail: d.Mail, Limiter: limiter})
	orgService := organizations.NewService(orgRepo, memberService, tx, recorder, d.Storage)
	authService, err := auth.NewService(auth.Deps{Repo: auth.NewRepository(d.DB), Users: userRepo, Tx: tx, Audit: recorder,
		Mail: d.Mail, Limiter: limiter, Invitations: memberService, Memberships: memberRepo, Settings: settingsService, Config: d.Config.Session})
	if err != nil {
		return nil, err
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true
	if err := r.SetTrustedProxies(d.Config.HTTP.TrustedProxies); err != nil {
		return nil, fmt.Errorf("TRUSTED_PROXIES: %w", err)
	}
	crossOrigin, err := httpx.CrossOrigin(d.Config.AppURL)
	if err != nil {
		return nil, err
	}
	r.Use(httpx.RequestContext())
	if d.Metrics != nil {
		r.Use(d.Metrics.Requests())
	}
	r.Use(httpx.AccessLog(d.Log), httpx.Recover(d.Log))
	r.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/readyz", readiness(d))
	if d.Config.HTTP.SwaggerEnabled {
		r.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))
	}
	r.NoRoute(func(c *gin.Context) { httpx.Fail(c, httpx.ErrNotFound) })
	r.NoMethod(func(c *gin.Context) {
		httpx.Fail(c, httpx.NewError(http.StatusMethodNotAllowed, "method_not_allowed", "This method is not supported here."))
	})

	authHandler := auth.NewHandler(authService, d.Config.SecureCookies())
	orgHandler := organizations.NewHandler(orgService)
	memberHandler := members.NewHandler(memberService)
	guard := rbac.NewGuard(memberRepo)
	templateService := templates.NewService(d.DB, tx, recorder)
	eventService := events.NewService(events.Deps{Repo: events.NewRepository(d.DB), Pages: templateService, Plans: planService, Orgs: orgRepo, Tx: tx, Audit: recorder,
		Storage: d.Storage, AppURL: d.Config.AppURL})
	eventHandler := events.NewHandler(eventService, guard)
	signer := security.NewSigner(d.Config.AppSecret)
	ticketService := tickets.NewService(d.DB, eventService, planService)
	bookingService := bookings.NewService(bookings.Deps{Repo: bookings.NewRepository(d.DB), Events: eventService, Tickets: ticketService,
		Outbox: notifications.NewOutbox(d.DB, d.Nudge), Tx: tx, Audit: recorder, Signer: signer, Limiter: limiter})
	eventService.OnCancel(bookingService.EventCancelled)
	bookingHandler := bookings.NewHandler(bookingService)
	checkinHandler := checkin.NewHandler(checkin.NewService(d.DB, tx, recorder, signer))
	websiteHandler := website.NewHandler(eventService, templateService, ticketService, planService)

	api := r.Group("/api/v1", httpx.SecurityHeaders(), crossOrigin,
		httpx.RateLimit(limiter, generalLimit, false),
		httpx.BodyLimit(maxJSONBody, func(c *gin.Context) bool {
			return c.FullPath() == organizations.LogoRoute || c.FullPath() == events.ImagesRoute // uploads
		}))
	files.NewHandler(d.Storage).Register(api)
	eventHandler.RegisterPublic(api)
	websiteHandler.RegisterPublic(api)
	bookingHandler.RegisterPublic(api.Group("", httpx.RateLimit(limiter, bookingLimit, false)))

	public := api.Group("", httpx.RateLimit(limiter, authLimit, true))
	authHandler.RegisterPublic(public)
	memberHandler.RegisterPublic(public)

	private := api.Group("", authHandler.Authenticate())
	authHandler.RegisterPrivate(private)
	users.NewHandler(users.NewService(userRepo)).Register(private)
	rbac.NewHandler(roleRepo).Register(private)

	org := private.Group("/organizations/:orgId", guard.Membership())
	orgHandler.Register(private, org, guard)
	memberHandler.Register(private, org, guard)
	event := private.Group("/events/:eventId", eventHandler.Access())
	eventHandler.Register(org, event)
	websiteHandler.Register(event, guard)
	tickets.NewHandler(ticketService).Register(event, guard)
	bookingHandler.Register(event, guard)
	checkinHandler.Register(event, guard)

	superAdmin := private.Group("/admin", auth.RequireSuperAdmin)
	templates.NewHandler(templateService).Register(private, superAdmin)
	subscriptions.NewHandler(planService).Register(org, superAdmin, guard)
	settings.NewHandler(settingsService).Register(api, superAdmin)
	reports.NewHandler(reports.NewService(d.DB), planService).Register(org, event, superAdmin, guard)
	admin.NewHandler(&admin.Service{DB: d.DB, Plans: planService, Orgs: orgService, OrgRepo: orgRepo, Users: userRepo, Sessions: authService,
		Tx: tx, Audit: recorder}).Register(superAdmin)

	return &App{Router: r, Events: eventService, Bookings: bookingService}, nil
}

// readiness checks the dependencies without which no request can succeed.
func readiness(d Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		checks := map[string]error{"redis": d.Redis.Ping(ctx).Err()}
		if db, err := d.DB.DB(); err != nil {
			checks["database"] = err
		} else {
			checks["database"] = db.PingContext(ctx)
		}
		status, body := http.StatusOK, map[string]string{}
		for name, err := range checks {
			body[name] = "ok"
			if err != nil {
				body[name] = "unavailable"
				status = http.StatusServiceUnavailable
				d.Log.ErrorContext(ctx, "readiness check failed", "dependency", name, "error", err)
			}
		}
		c.JSON(status, body)
	}
}
