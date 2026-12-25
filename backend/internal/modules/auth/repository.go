package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"instantevent/internal/modules/users"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/identity"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) createSession(ctx context.Context, s *Session) error {
	return database.Conn(ctx, r.db).Create(s).Error
}

type sessionRow struct {
	identity.Principal
	LastSeenAt time.Time
}

// activeSession finds a live session whose user is still active.
func (r *Repository) activeSession(ctx context.Context, hash []byte, now, idleSince time.Time) (sessionRow, error) {
	var row sessionRow
	err := database.Conn(ctx, r.db).Raw(`
		SELECT s.id AS session_id, s.last_seen_at, u.id AS user_id, u.email, u.locale, u.is_super_admin
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ? AND s.last_seen_at > ? AND u.status = ?`,
		hash, now, idleSince, users.StatusActive).Take(&row).Error
	return row, err
}

func (r *Repository) touchSession(ctx context.Context, id uuid.UUID, now time.Time) error {
	return database.Conn(ctx, r.db).Model(&Session{}).Where("id = ?", id).Update("last_seen_at", now).Error
}

func (r *Repository) deleteSession(ctx context.Context, id uuid.UUID) error {
	return database.Conn(ctx, r.db).Where("id = ?", id).Delete(&Session{}).Error
}

// deleteUserSessions keeps the session given in except, which may be uuid.Nil.
func (r *Repository) deleteUserSessions(ctx context.Context, userID, except uuid.UUID) error {
	return database.Conn(ctx, r.db).Where("user_id = ? AND id <> ?", userID, except).Delete(&Session{}).Error
}

// replaceToken stores a token and invalidates older ones with the same purpose.
func (r *Repository) replaceToken(ctx context.Context, t *userToken) error {
	db := database.Conn(ctx, r.db)
	if err := db.Where("user_id = ? AND purpose = ? AND used_at IS NULL", t.UserID, t.Purpose).
		Delete(&userToken{}).Error; err != nil {
		return err
	}
	return db.Create(t).Error
}

// consumeToken marks a valid token as used. The single UPDATE makes concurrent use impossible.
func (r *Repository) consumeToken(ctx context.Context, purpose tokenPurpose, hash []byte, now time.Time) (userToken, error) {
	var t userToken
	res := database.Conn(ctx, r.db).Model(&t).Clauses(clause.Returning{}).
		Where("token_hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?", hash, purpose, now).
		Update("used_at", now)
	if res.Error == nil && res.RowsAffected == 0 {
		return t, database.ErrNotFound
	}
	return t, res.Error
}

// Purge deletes expired sessions and tokens and returns how many rows were removed.
func (r *Repository) Purge(ctx context.Context, now, idleSince time.Time) (int64, error) {
	s := database.Conn(ctx, r.db).Where("expires_at < ? OR last_seen_at < ?", now, idleSince).Delete(&Session{})
	if s.Error != nil {
		return 0, s.Error
	}
	t := database.Conn(ctx, r.db).Where("expires_at < ?", now).Delete(&userToken{})
	return s.RowsAffected + t.RowsAffected, t.Error
}
