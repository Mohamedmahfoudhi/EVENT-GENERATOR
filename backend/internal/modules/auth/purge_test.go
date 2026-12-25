package auth_test

import (
	"context"
	"testing"
	"time"

	"instantevent/internal/modules/auth"
	"instantevent/internal/testutil"
)

func TestPurgeRemovesOnlyExpiredRows(t *testing.T) {
	t.Parallel()
	db := testutil.Database(t)
	err := db.Exec(`
		WITH u AS (INSERT INTO users (email, password_hash, full_name) VALUES ('a@example.tn', 'x', 'A') RETURNING id),
		s AS (INSERT INTO sessions (user_id, token_hash, last_seen_at, expires_at)
			SELECT id, h::bytea, now() - seen, now() + life FROM u, (VALUES
				('live', interval '1 hour', interval '1 day'),
				('idle', interval '3 days', interval '1 day'),
				('old',  interval '1 hour', interval '-1 day')) v (h, seen, life))
		INSERT INTO user_tokens (user_id, purpose, token_hash, expires_at)
			SELECT id, 'password_reset', h::bytea, now() + life FROM u, (VALUES
				('live', interval '1 hour'), ('old', interval '-1 hour')) v (h, life)`).Error
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	n, err := auth.NewRepository(db).Purge(context.Background(), now, now.Add(-48*time.Hour))
	if err != nil || n != 3 {
		t.Fatalf("purged %d rows, err %v, want 3", n, err)
	}
	var left int64
	db.Raw("SELECT (SELECT count(*) FROM sessions) + (SELECT count(*) FROM user_tokens)").Scan(&left)
	if left != 2 {
		t.Errorf("%d rows left, want 2", left)
	}
}
