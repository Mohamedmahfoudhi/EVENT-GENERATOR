package ratelimit_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"instantevent/internal/platform/ratelimit"
	"instantevent/internal/testutil"
)

func TestAllowIsExactUnderConcurrency(t *testing.T) {
	t.Parallel()
	l := ratelimit.New(testutil.Redis(t), "test-"+uuid.NewString())
	rule := ratelimit.Rule{Name: "r", Limit: 10, Window: time.Minute}
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			if ok, _, err := l.Allow(context.Background(), rule, "x"); err != nil {
				t.Error(err)
			} else if ok {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 10 {
		t.Fatalf("allowed %d, want 10", allowed.Load())
	}
	if ok, _, _ := l.Allow(context.Background(), rule, "other"); !ok {
		t.Error("subjects must not share a counter")
	}
	ok, retry, _ := l.Allow(context.Background(), rule, "x")
	if ok || retry <= 0 || retry > time.Minute {
		t.Errorf("ok %v, retry %v", ok, retry)
	}
	if err := l.Reset(context.Background(), rule, "x"); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := l.Allow(context.Background(), rule, "x"); !ok {
		t.Error("still blocked after reset")
	}
}

func TestAllowRecoversAfterWindow(t *testing.T) {
	t.Parallel()
	l := ratelimit.New(testutil.Redis(t), "test-"+uuid.NewString())
	rule := ratelimit.Rule{Name: "r", Limit: 1, Window: 200 * time.Millisecond}
	ctx := context.Background()
	first, _, _ := l.Allow(ctx, rule, "x")
	second, _, _ := l.Allow(ctx, rule, "x")
	time.Sleep(300 * time.Millisecond)
	third, _, _ := l.Allow(ctx, rule, "x")
	if !first || second || !third {
		t.Fatalf("got %v %v %v", first, second, third)
	}
}

func TestAllowReportsOutage(t *testing.T) {
	t.Parallel()
	c := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	defer c.Close()
	if _, _, err := ratelimit.New(c, "x").Allow(context.Background(), ratelimit.Rule{Name: "r", Limit: 1, Window: time.Second}, "x"); err == nil {
		t.Fatal("expected an error")
	}
}
