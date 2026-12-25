package httpx

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"instantevent/internal/platform/database"
	"instantevent/internal/platform/identity"
	"instantevent/internal/platform/ratelimit"
)

const maxUserAgent = 400

// RequestContext assigns a request ID and stores request details in the context.
func RequestContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := database.NewID().String()
		c.Header("X-Request-ID", id)
		ua := strings.ToValidUTF8(c.Request.UserAgent(), "")
		if len(ua) > maxUserAgent {
			ua = strings.ToValidUTF8(ua[:maxUserAgent], "")
		}
		ctx := identity.WithRequest(c.Request.Context(), identity.Request{ID: id, IP: c.ClientIP(), UserAgent: ua})
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// AccessLog logs the route pattern, not the raw URL, so that identifiers and queries stay out of logs.
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		level := slog.LevelInfo
		if c.Writer.Status() >= http.StatusInternalServerError {
			level = slog.LevelError
		}
		log.Log(c.Request.Context(), level, "http request",
			"method", c.Request.Method, "route", c.FullPath(), "status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(), "ip", c.ClientIP())
	}
}

func Recover(log *slog.Logger) gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, v any) {
		log.ErrorContext(c.Request.Context(), "panic", "value", fmt.Sprint(v), "stack", string(debug.Stack()))
		Fail(c, NewError(http.StatusInternalServerError, "internal_error", "Something went wrong on our side."))
	})
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		// Answers are data. Nothing in them may run or be framed, even when a browser opens one directly.
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		h.Set("Cache-Control", "no-store")
		c.Next()
	}
}

// BodyLimit caps the body size. A later, larger limit on a route has no effect, so uploads
// must be excluded by path when this is registered globally.
func BodyLimit(limit int64, except func(*gin.Context) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if except == nil || !except(c) {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}

// CrossOrigin rejects state-changing requests coming from another website.
func CrossOrigin(trustedOrigin string) (gin.HandlerFunc, error) {
	p := http.NewCrossOriginProtection()
	if err := p.AddTrustedOrigin(trustedOrigin); err != nil {
		return nil, fmt.Errorf("trusted origin: %w", err)
	}
	return func(c *gin.Context) {
		if err := p.Check(c.Request); err != nil {
			Fail(c, Forbidden("cross_origin_request", "Requests from another origin are not allowed."))
			return
		}
		c.Next()
	}, nil
}

// RateLimit limits by client IP. With failClosed, requests are refused while Redis is down.
func RateLimit(l *ratelimit.Limiter, rule ratelimit.Rule, failClosed bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ok, retry, err := l.Allow(c.Request.Context(), rule, c.ClientIP())
		switch {
		case err != nil:
			slog.ErrorContext(c.Request.Context(), "rate limiter unavailable", "error", err)
			if failClosed {
				Fail(c, ErrUnavailable)
				return
			}
		case !ok:
			Fail(c, TooManyRequests(retry))
			return
		}
		c.Next()
	}
}
