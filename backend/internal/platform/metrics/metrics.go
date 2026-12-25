// Package metrics publishes numbers for Prometheus on a port of its own, which must stay private.
package metrics

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gorm.io/gorm"
)

type Metrics struct {
	registry *prometheus.Registry
	requests *prometheus.HistogramVec
	jobs     *prometheus.CounterVec
}

// New collects the numbers of the process and of its database pool.
func New(db *sql.DB) *Metrics {
	m := &Metrics{registry: prometheus.NewRegistry(),
		requests: prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "Duration of requests by route.",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 10}}, []string{"method", "route", "status"}),
		jobs: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "jobs_total", Help: "Background jobs by type and result."}, []string{"type", "result"})}
	m.registry.MustRegister(m.requests, m.jobs, collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}), collectors.NewDBStatsCollector(db, "main"))
	return m
}

// Requests measures every request. The label is the pattern of the route, never the address, which has IDs.
func (m *Metrics) Requests() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "none"
		}
		m.requests.WithLabelValues(method(c.Request.Method), route, strconv.Itoa(c.Writer.Status())).Observe(time.Since(start).Seconds())
	}
}

// method keeps invented methods from creating series without end.
func method(m string) string {
	switch m {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
		return m
	}
	return "other"
}

func (m *Metrics) Job(kind string, err error) {
	result := "done"
	if err != nil {
		result = "failed"
	}
	m.jobs.WithLabelValues(kind, result).Inc()
}

// WatchNotifications publishes the state of the outbox. It is read when Prometheus asks.
func (m *Metrics) WatchNotifications(db *gorm.DB) { m.registry.MustRegister(outbox{db}) }

type outbox struct{ db *gorm.DB }

var (
	waiting = prometheus.NewDesc("notifications_pending", "Emails of bookings that wait to be sent.", nil, nil)
	oldest  = prometheus.NewDesc("notifications_oldest_seconds", "Age of the oldest email that waits.", nil, nil)
	failed  = prometheus.NewDesc("notifications_failed", "Emails given up after every retry, in the last two days.", nil, nil)
)

func (outbox) Describe(ch chan<- *prometheus.Desc) { ch <- waiting; ch <- oldest; ch <- failed }

func (o outbox) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var n struct {
		Waiting, Failed int64
		Oldest          float64
	}
	err := o.db.WithContext(ctx).Raw(`SELECT count(*) FILTER (WHERE status = 'pending') AS waiting,
			count(*) FILTER (WHERE status = 'failed') AS failed,
			coalesce(extract(epoch FROM now() - min(created_at) FILTER (WHERE status = 'pending')), 0) AS oldest
		FROM notifications WHERE status = 'pending' OR (status = 'failed' AND created_at > now() - interval '2 days')`).Scan(&n).Error
	if err != nil {
		ch <- prometheus.NewInvalidMetric(waiting, err)
		return
	}
	ch <- prometheus.MustNewConstMetric(waiting, prometheus.GaugeValue, float64(n.Waiting))
	ch <- prometheus.MustNewConstMetric(oldest, prometheus.GaugeValue, n.Oldest)
	ch <- prometheus.MustNewConstMetric(failed, prometheus.GaugeValue, float64(n.Failed))
}

func (m *Metrics) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{ErrorHandling: promhttp.ContinueOnError}))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	return mux
}

// Serve listens until the context ends. An empty address turns it off.
func (m *Metrics) Serve(ctx context.Context, addr string) {
	if addr == "" {
		return
	}
	srv := &http.Server{Addr: addr, Handler: m.Handler(), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second}
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("metrics are not available", "error", err)
		}
	}()
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
}
