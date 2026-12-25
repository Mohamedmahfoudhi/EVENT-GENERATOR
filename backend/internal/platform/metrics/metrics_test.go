package metrics_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"instantevent/internal/platform/metrics"
	"instantevent/internal/testutil"
)

func TestMetrics(t *testing.T) {
	t.Parallel()
	db := testutil.Database(t)
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	m := metrics.New(pool)
	m.WatchNotifications(db)
	m.Job("mail", nil)
	m.Job("mail", errors.New("refused"))

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(m.Requests())
	r.GET("/events/:id", func(c *gin.Context) { c.Status(http.StatusTeapot) })
	for _, req := range [][2]string{{"GET", "/events/secret-id"}, {"BREW", "/nowhere"}} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(context.Background(), req[0], req[1], nil))
	}

	w := httptest.NewRecorder()
	m.Handler().ServeHTTP(w, httptest.NewRequestWithContext(context.Background(), "GET", "/metrics", nil))
	got := w.Body.String()
	for _, line := range []string{
		`http_request_duration_seconds_count{method="GET",route="/events/:id",status="418"} 1`,
		`http_request_duration_seconds_count{method="other",route="none",status="404"} 1`,
		`jobs_total{result="done",type="mail"} 1`, `jobs_total{result="failed",type="mail"} 1`,
		"notifications_pending 0", "notifications_failed 0", "notifications_oldest_seconds 0", "go_sql_open_connections",
	} {
		if !strings.Contains(got, line) {
			t.Errorf("%s is missing", line)
		}
	}
	if strings.Contains(got, "secret-id") {
		t.Error("an address appears in a label")
	}
}
