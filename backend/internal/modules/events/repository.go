package events

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"instantevent/internal/platform/database"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

func (r *Repository) create(ctx context.Context, e *Event) error {
	db := database.Conn(ctx, r.db)
	if err := db.Omit("Translations", "Cover").Create(e).Error; err != nil {
		return err
	}
	return r.replaceTranslations(ctx, e.ID, e.Translations)
}

// claimSlug records a slug for an event. An event may take back one of its own old slugs.
func (r *Repository) claimSlug(ctx context.Context, slug string, eventID uuid.UUID) (bool, error) {
	db := database.Conn(ctx, r.db)
	if err := db.Exec(`INSERT INTO event_slugs (slug, event_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, slug, eventID).Error; err != nil {
		return false, err
	}
	var owner uuid.UUID
	err := db.Raw(`SELECT event_id FROM event_slugs WHERE slug = ?`, slug).Row().Scan(&owner)
	return owner == eventID, err
}

func (r *Repository) slugOwner(ctx context.Context, slug string) (uuid.UUID, error) {
	var ids []uuid.UUID
	err := database.Conn(ctx, r.db).Raw(`SELECT event_id FROM event_slugs WHERE slug = ?`, slug).Scan(&ids).Error
	if err != nil || len(ids) == 0 {
		return uuid.Nil, err
	}
	return ids[0], nil
}

func (r *Repository) replaceTranslations(ctx context.Context, id uuid.UUID, list []Translation) error {
	db := database.Conn(ctx, r.db)
	if err := db.Where("event_id = ?", id).Delete(&Translation{}).Error; err != nil {
		return err
	}
	for i := range list {
		list[i].EventID = id
	}
	return db.Create(&list).Error
}

func (r *Repository) full(ctx context.Context) *gorm.DB {
	return database.Conn(ctx, r.db).Preload("Translations").Preload("Cover")
}

func (r *Repository) ByID(ctx context.Context, id uuid.UUID) (Event, error) {
	var e Event
	err := r.full(ctx).Where("id = ?", id).Take(&e).Error
	return e, err
}

// Lock reads the event and blocks concurrent changes to it until commit.
func (r *Repository) Lock(ctx context.Context, id uuid.UUID) (Event, error) {
	var e Event
	err := r.full(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&e).Error
	return e, err
}

// BySlug also finds events by one of their old slugs.
func (r *Repository) BySlug(ctx context.Context, slug string) (Event, error) {
	var e Event
	err := r.full(ctx).Where("id = (SELECT event_id FROM event_slugs WHERE slug = ?)", slug).Take(&e).Error
	return e, err
}

func (r *Repository) update(ctx context.Context, id uuid.UUID, values map[string]any) error {
	return database.Conn(ctx, r.db).Model(&Event{}).Where("id = ?", id).Updates(values).Error
}

func (r *Repository) delete(ctx context.Context, id uuid.UUID) error {
	return database.Conn(ctx, r.db).Where("id = ?", id).Delete(&Event{}).Error
}

// Filter selects events of one organization. MemberID limits the list to assigned events.
type Filter struct {
	OrganizationID uuid.UUID
	MemberID       *uuid.UUID
	Status         string
	Search         string
	Page, PerPage  int
}

const titleMatches = "EXISTS (SELECT 1 FROM event_translations t WHERE t.event_id = events.id AND t.title ILIKE ?)"

func (r *Repository) list(ctx context.Context, f Filter) ([]Event, int64, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		db = db.Where("organization_id = ?", f.OrganizationID)
		if f.MemberID != nil {
			db = db.Where("id IN (SELECT event_id FROM event_assignments WHERE member_id = ?)", *f.MemberID)
		}
		if f.Status != "" {
			db = db.Where("status = ?", f.Status)
		}
		if f.Search != "" {
			db = db.Where(titleMatches, database.Contains(f.Search))
		}
		return db
	}
	return r.page(ctx, scope, "starts_at DESC, id DESC", f.Page, f.PerPage)
}

func (r *Repository) listPublic(ctx context.Context, search, category string, now time.Time, page, perPage int) ([]Event, int64, error) {
	scope := func(db *gorm.DB) *gorm.DB {
		db = db.Where("status = 'published' AND visibility = 'public' AND ends_at > ?", now).
			Where("organization_id IN (SELECT id FROM organizations WHERE status = 'active')")
		if category != "" {
			db = db.Where("category = ?", category)
		}
		if search != "" {
			like := database.Contains(search)
			db = db.Where("("+titleMatches+" OR venue_city ILIKE ?)", like, like)
		}
		return db
	}
	return r.page(ctx, scope, "starts_at, id", page, perPage)
}

func (r *Repository) page(ctx context.Context, scope func(*gorm.DB) *gorm.DB, order string, page, perPage int) ([]Event, int64, error) {
	var total int64
	if err := database.Conn(ctx, r.db).Model(&Event{}).Scopes(scope).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []Event
	err := r.full(ctx).Scopes(scope, database.Paginate(page, perPage)).Order(order).Find(&list).Error
	return list, total, err
}

func (r *Repository) IsAssigned(ctx context.Context, eventID, memberID uuid.UUID) (bool, error) {
	var n int64
	err := database.Conn(ctx, r.db).Table("event_assignments").Where("event_id = ? AND member_id = ?", eventID, memberID).Count(&n).Error
	return n > 0, err
}

// assign adds members of the same organization only. It returns how many were added.
func (r *Repository) assign(ctx context.Context, eventID uuid.UUID, memberIDs []uuid.UUID) (int64, error) {
	if len(memberIDs) == 0 {
		return 0, nil
	}
	res := database.Conn(ctx, r.db).Exec(`
		INSERT INTO event_assignments (event_id, member_id)
		SELECT e.id, m.id FROM events e JOIN organization_members m ON m.organization_id = e.organization_id
		WHERE e.id = ? AND m.id IN ?`, eventID, memberIDs)
	return res.RowsAffected, res.Error
}

func (r *Repository) clearAssignments(ctx context.Context, eventID uuid.UUID) error {
	return database.Conn(ctx, r.db).Exec("DELETE FROM event_assignments WHERE event_id = ?", eventID).Error
}

func (r *Repository) assignees(ctx context.Context, eventID uuid.UUID) ([]AssigneeResponse, error) {
	list := []AssigneeResponse{}
	err := database.Conn(ctx, r.db).Raw(`
		SELECT m.id AS member_id, u.full_name, u.email, r.key AS role
		FROM event_assignments a JOIN organization_members m ON m.id = a.member_id
		JOIN users u ON u.id = m.user_id JOIN roles r ON r.id = m.role_id
		WHERE a.event_id = ? ORDER BY r.position, lower(u.full_name), m.id`, eventID).Scan(&list).Error
	return list, err
}

func (r *Repository) createImage(ctx context.Context, i *Image) error {
	return database.Conn(ctx, r.db).Create(i).Error
}

// ownsImages reports whether every image belongs to the event.
func (r *Repository) ownsImages(ctx context.Context, eventID uuid.UUID, ids []uuid.UUID) (bool, error) {
	unique := map[uuid.UUID]bool{}
	for _, id := range ids {
		unique[id] = true
	}
	if len(unique) == 0 {
		return true, nil
	}
	var n int64
	err := database.Conn(ctx, r.db).Model(&Image{}).Where("event_id = ? AND id IN ?", eventID, ids).Count(&n).Error
	return n == int64(len(unique)), err
}

func (r *Repository) images(ctx context.Context, eventID uuid.UUID, ids []*uuid.UUID) (map[uuid.UUID]ImageResponse, error) {
	var list []Image
	if err := database.Conn(ctx, r.db).Where("event_id = ? AND id IN ?", eventID, ids).Find(&list).Error; err != nil {
		return nil, err
	}
	out := map[uuid.UUID]ImageResponse{}
	for _, i := range list {
		out[i.ID] = *newImage(&i)
	}
	return out, nil
}

func (r *Repository) imageKeys(ctx context.Context, eventID uuid.UUID) ([]string, error) {
	var keys []string
	err := database.Conn(ctx, r.db).Model(&Image{}).Where("event_id = ?", eventID).Pluck("key", &keys).Error
	return keys, err
}

func (r *Repository) program(ctx context.Context, eventID uuid.UUID) (Program, error) {
	var p Program
	db := func() *gorm.DB {
		return database.Conn(ctx, r.db).Where("event_id = ?", eventID).Order("position")
	}
	if err := db().Preload("Photo").Find(&p.Speakers).Error; err != nil {
		return p, err
	}
	byPosition := func(db *gorm.DB) *gorm.DB { return db.Order("event_speakers.position") }
	if err := db().Preload("Speakers", byPosition).Find(&p.Sessions).Error; err != nil {
		return p, err
	}
	return p, db().Preload("Logo").Find(&p.Sponsors).Error
}

func (r *Repository) replaceProgram(ctx context.Context, eventID uuid.UUID, p Program) error {
	db := database.Conn(ctx, r.db)
	for _, model := range []any{&Session{}, &Speaker{}, &Sponsor{}} {
		if err := db.Where("event_id = ?", eventID).Delete(model).Error; err != nil {
			return err
		}
	}
	if len(p.Speakers) > 0 {
		if err := db.Omit("Photo").Create(&p.Speakers).Error; err != nil {
			return err
		}
	}
	if len(p.Sessions) > 0 {
		// Omit("Speakers.*") writes the join table without touching the speakers.
		if err := db.Omit("Speakers.*").Create(&p.Sessions).Error; err != nil {
			return err
		}
	}
	if len(p.Sponsors) > 0 {
		return db.Omit("Logo").Create(&p.Sponsors).Error
	}
	return nil
}

func (r *Repository) addSeats(ctx context.Context, id uuid.UUID, n int) error {
	return database.Conn(ctx, r.db).Exec("UPDATE events SET seats_reserved = seats_reserved + ? WHERE id = ?", n, id).Error
}

// CompleteEnded closes the life cycle of events whose end has passed.
func (r *Repository) CompleteEnded(ctx context.Context, now time.Time) (int64, error) {
	res := database.Conn(ctx, r.db).Exec(`
		UPDATE events SET status = 'completed', updated_at = ? WHERE status IN ('published', 'closed') AND ends_at <= ?`, now, now)
	return res.RowsAffected, res.Error
}

// deleteUnusedImages removes the rows of old images that nothing references and returns their keys.
func (r *Repository) deleteUnusedImages(ctx context.Context, before time.Time) ([]string, error) {
	var keys []string
	err := database.Conn(ctx, r.db).Raw(`
		DELETE FROM event_images i WHERE i.created_at < ?
			AND NOT EXISTS (SELECT 1 FROM events e WHERE e.cover_image_id = i.id)
			AND NOT EXISTS (SELECT 1 FROM event_speakers s WHERE s.photo_id = i.id)
			AND NOT EXISTS (SELECT 1 FROM event_sponsors s WHERE s.logo_id = i.id)
			AND NOT EXISTS (SELECT 1 FROM event_pages p WHERE p.event_id = i.event_id AND strpos(p.config::text, i.id::text) > 0)
		RETURNING i.key`, before).Scan(&keys).Error
	return keys, err
}
