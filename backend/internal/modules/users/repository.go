package users

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"instantevent/internal/platform/database"
)

// EmailConstraint is the unique index on lower(email).
const EmailConstraint = "users_email_key"

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, u *User) error {
	return database.Conn(ctx, r.db).Create(u).Error
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (User, error) {
	var u User
	err := database.Conn(ctx, r.db).Where("id = ?", id).Take(&u).Error
	return u, err
}

// ByEmail expects a normalized address.
func (r *Repository) ByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := database.Conn(ctx, r.db).Where("lower(email) = ?", email).Take(&u).Error
	return u, err
}

func (r *Repository) update(ctx context.Context, id uuid.UUID, values map[string]any) error {
	res := database.Conn(ctx, r.db).Model(&User{}).Where("id = ?", id).Updates(values)
	if res.Error == nil && res.RowsAffected == 0 {
		return database.ErrNotFound
	}
	return res.Error
}

func (r *Repository) UpdateProfile(ctx context.Context, id uuid.UUID, fullName, locale string) error {
	return r.update(ctx, id, map[string]any{"full_name": fullName, "locale": locale})
}

func (r *Repository) SetPassword(ctx context.Context, id uuid.UUID, hash string) error {
	return r.update(ctx, id, map[string]any{"password_hash": hash})
}

// MarkVerified keeps the first verification date.
func (r *Repository) MarkVerified(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.update(ctx, id, map[string]any{"email_verified_at": gorm.Expr("COALESCE(email_verified_at, ?)", at)})
}

func (r *Repository) MarkLogin(ctx context.Context, id uuid.UUID, at time.Time) error {
	return r.update(ctx, id, map[string]any{"last_login_at": at})
}

func (r *Repository) SetStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.update(ctx, id, map[string]any{"status": status})
}

func (r *Repository) SetSuperAdmin(ctx context.Context, id uuid.UUID, v bool) error {
	return r.update(ctx, id, map[string]any{"is_super_admin": v})
}

// ReplaceUnverified overwrites a pending registration. It never touches a verified account.
func (r *Repository) ReplaceUnverified(ctx context.Context, u User) (bool, error) {
	res := database.Conn(ctx, r.db).Model(&User{}).Where("id = ? AND email_verified_at IS NULL", u.ID).
		Updates(map[string]any{
			"password_hash": u.PasswordHash, "full_name": u.FullName, "locale": u.Locale,
			"email_verified_at": u.EmailVerifiedAt,
		})
	return res.RowsAffected == 1, res.Error
}

func (r *Repository) List(ctx context.Context, search string, page, perPage int) ([]User, int64, error) {
	matching := func(db *gorm.DB) *gorm.DB {
		if search == "" {
			return db
		}
		like := database.Contains(search)
		return db.Where("full_name ILIKE ? OR email ILIKE ?", like, like)
	}
	var total int64
	if err := database.Conn(ctx, r.db).Model(&User{}).Scopes(matching).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []User
	err := database.Conn(ctx, r.db).Scopes(matching, database.Paginate(page, perPage)).Order("created_at DESC, id DESC").Find(&list).Error
	return list, total, err
}
