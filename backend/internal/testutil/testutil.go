// Package testutil provides throwaway databases and fakes for integration tests.
package testutil

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"instantevent/internal/modules/notifications"
	"instantevent/internal/platform/config"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/storage"
)

// Env returns a variable needed by integration tests. Without it the test is skipped,
// unless REQUIRE_INTEGRATION is set, in which case it fails. `make test` sets it.
func Env(t *testing.T, name string) string {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		if os.Getenv("REQUIRE_INTEGRATION") != "" {
			t.Fatalf("%s is not set", name)
		}
		t.Skipf("%s is not set, use `make test` to run integration tests", name)
	}
	return v
}

// EmptyDatabase creates a database without any schema and drops it after the test.
func EmptyDatabase(t *testing.T) string {
	t.Helper()
	adminURL := Env(t, "TEST_DATABASE_URL")
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatalf("connect to test server: %v", err)
	}
	name := "ie_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("create test database: %v", err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
		_ = admin.Close(ctx)
	})
	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	return u.String()
}

// Database returns a migrated, empty database.
func Database(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := EmptyDatabase(t)
	if err := database.MigrateUp(dsn); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(context.Background(), config.Database{URL: dsn, MaxOpenConns: 10, MaxIdleConns: 5},
		slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if pool, err := db.DB(); err == nil {
			_ = pool.Close()
		}
	})
	return db
}

func Redis(t *testing.T) *redis.Client {
	t.Helper()
	opts, err := redis.ParseURL(Env(t, "TEST_REDIS_URL"))
	if err != nil {
		t.Fatal(err)
	}
	c := redis.NewClient(opts)
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// Outbox records emails instead of queueing them.
type Outbox struct {
	mu     sync.Mutex
	emails []notifications.Email
}

func (o *Outbox) Dispatch(_ context.Context, e notifications.Email) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.emails = append(o.emails, e)
	return nil
}

func (o *Outbox) Count() int {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(o.emails)
}

// Last returns the latest email sent to an address.
func (o *Outbox) Last(t *testing.T, to string) notifications.Email {
	t.Helper()
	o.mu.Lock()
	defer o.mu.Unlock()
	for i := len(o.emails) - 1; i >= 0; i-- {
		if o.emails[i].To == to {
			return o.emails[i]
		}
	}
	t.Fatalf("no email was sent to %s", to)
	return notifications.Email{}
}

// Token extracts the one-time token from an email link.
func Token(t *testing.T, e notifications.Email) string {
	t.Helper()
	u, err := url.Parse(e.Path)
	if err != nil || u.Query().Get("token") == "" {
		t.Fatalf("no token in %q", e.Path)
	}
	return u.Query().Get("token")
}

// MemoryStorage keeps files in memory.
type MemoryStorage struct {
	mu    sync.Mutex
	files map[string][]byte
}

func NewMemoryStorage() *MemoryStorage { return &MemoryStorage{files: map[string][]byte{}} }

func (m *MemoryStorage) Put(_ context.Context, key, _ string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if key == "" {
		return errors.New("empty key")
	}
	m.files[key] = bytes.Clone(data)
	return nil
}

func (m *MemoryStorage) Get(_ context.Context, key string) (storage.Object, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.files[key]
	if !ok {
		return storage.Object{}, storage.ErrNotFound
	}
	return storage.Object{Body: io.NopCloser(bytes.NewReader(data)), Size: int64(len(data))}, nil
}

func (m *MemoryStorage) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.files, key)
	return nil
}

func (m *MemoryStorage) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.files)
}
