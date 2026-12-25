// Package ratelimit counts requests in fixed windows stored in Redis.
package ratelimit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Rule allows Limit hits per Window. Name separates the counters of different rules.
type Rule struct {
	Name   string
	Limit  int64
	Window time.Duration
}

// The increment and the expiry must be atomic, or a crash between them would leave a permanent block.
var hit = redis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then redis.call('PEXPIRE', KEYS[1], ARGV[1]) end
return {n, redis.call('PTTL', KEYS[1])}`)

type Limiter struct {
	rdb    redis.UniversalClient
	prefix string
}

func New(rdb redis.UniversalClient, prefix string) *Limiter {
	return &Limiter{rdb: rdb, prefix: prefix}
}

// Allow records one hit. When the limit is exceeded it returns the time left in the window.
func (l *Limiter) Allow(ctx context.Context, rule Rule, subject string) (bool, time.Duration, error) {
	res, err := hit.Run(ctx, l.rdb, []string{l.key(rule, subject)}, rule.Window.Milliseconds()).Int64Slice()
	if err != nil {
		return false, 0, fmt.Errorf("rate limit %s: %w", rule.Name, err)
	}
	return res[0] <= rule.Limit, time.Duration(res[1]) * time.Millisecond, nil
}

// Reset clears a counter, for example after a successful login.
func (l *Limiter) Reset(ctx context.Context, rule Rule, subject string) error {
	return l.rdb.Del(ctx, l.key(rule, subject)).Err()
}

// Subjects are hashed so that email addresses do not appear in Redis keys.
func (l *Limiter) key(rule Rule, subject string) string {
	sum := sha256.Sum256([]byte(subject))
	return l.prefix + ":ratelimit:" + rule.Name + ":" + hex.EncodeToString(sum[:16])
}
