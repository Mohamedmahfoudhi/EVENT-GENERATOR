package organizations

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"instantevent/internal/platform/database"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, o *Organization) error {
	return database.Conn(ctx, r.db).Create(o).Error
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (Organization, error) {
	var o Organization
	err := database.Conn(ctx, r.db).Where("id = ?", id).Take(&o).Error
	return o, err
}

// Lock reads the organization and blocks concurrent changes to it and its team until commit.
func (r *Repository) Lock(ctx context.Context, id uuid.UUID) (Organization, error) {
	var o Organization
	err := database.Conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&o).Error
	return o, err
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, values map[string]any) error {
	res := database.Conn(ctx, r.db).Model(&Organization{}).Where("id = ?", id).Updates(values)
	if res.Error == nil && res.RowsAffected == 0 {
		return database.ErrNotFound
	}
	return res.Error
}

func (r *Repository) List(ctx context.Context, page, perPage int) ([]Organization, int64, error) {
	var total int64
	if err := database.Conn(ctx, r.db).Model(&Organization{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []Organization
	err := database.Conn(ctx, r.db).Scopes(database.Paginate(page, perPage)).Order("created_at DESC, id DESC").Find(&list).Error
	return list, total, err
}
