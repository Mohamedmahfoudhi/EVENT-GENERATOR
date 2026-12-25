package templates

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"instantevent/internal/modules/audit"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
)

type Template struct {
	ID          uuid.UUID `json:"id"`
	Key         string    `json:"key"`
	Category    string    `json:"category"`
	Name        i18n.Text `json:"name"`
	Description i18n.Text `json:"description"`
	Config      Config    `json:"config"`
	Position    int       `json:"position"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Page is the design of one event: its own copy, independent from the template it started from.
type Page struct {
	EventID    uuid.UUID  `gorm:"primaryKey" json:"-"`
	TemplateID *uuid.UUID `json:"template_id"`
	Config     Config     `json:"config"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (Page) TableName() string { return "event_pages" }

// Input describes a template. Its images are always empty, because images belong to events.
type Input struct {
	Key         string    `json:"key" validate:"required,max=60,lowercase"`
	Category    string    `json:"category" validate:"required,oneof=seminar conference training workshop networking corporate public forum"`
	Name        i18n.Text `json:"name" validate:"required,min=1,loc=80"`
	Description i18n.Text `json:"description" validate:"loc=300"`
	Config      Config    `json:"config"`
	Position    int       `json:"position" validate:"min=0,max=1000"`
	Active      bool      `json:"active"`
}

var (
	errUnknown  = httpx.BadRequest("unknown_template", "This template does not exist or is no longer offered.")
	errKeyTaken = httpx.Conflict("template_key_taken", "Another template uses this key.")
	errLast     = httpx.Conflict("last_template", "At least one template must stay available.")
)

type Service struct {
	db    *gorm.DB
	tx    *database.TxManager
	audit *audit.Recorder
}

func NewService(db *gorm.DB, tx *database.TxManager, a *audit.Recorder) *Service {
	return &Service{db: db, tx: tx, audit: a}
}

func (s *Service) List(ctx context.Context, all bool) ([]Template, error) {
	list := []Template{}
	db := database.Conn(ctx, s.db).Order("position, key")
	if !all {
		db = db.Where("active")
	}
	return list, db.Find(&list).Error
}

// Attach gives a new event a copy of a template, or of the first one when none is chosen.
func (s *Service) Attach(ctx context.Context, eventID uuid.UUID, templateID *uuid.UUID) error {
	var t Template
	db := database.Conn(ctx, s.db).Where("active").Order("position, key")
	if templateID != nil {
		db = db.Where("id = ?", *templateID)
	}
	err := db.Take(&t).Error
	if errors.Is(err, database.ErrNotFound) {
		return errUnknown
	}
	if err != nil {
		return err
	}
	return s.SavePage(ctx, Page{EventID: eventID, TemplateID: &t.ID, Config: t.Config})
}

func (s *Service) Page(ctx context.Context, eventID uuid.UUID) (Page, error) {
	var p Page
	err := database.Conn(ctx, s.db).Where("event_id = ?", eventID).Take(&p).Error
	return p, err
}

// SavePage stores the design of an event. The caller has checked the configuration and the images.
func (s *Service) SavePage(ctx context.Context, p Page) error {
	p.UpdatedAt = time.Now().UTC()
	return database.Conn(ctx, s.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "event_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"template_id", "config", "updated_at"}),
	}).Create(&p).Error
}

// Exists reports whether a template is known, active or not.
func (s *Service) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	var n int64
	err := database.Conn(ctx, s.db).Model(&Template{}).Where("id = ?", id).Count(&n).Error
	return n > 0, err
}

// Save creates a template when id is nil, or replaces it.
func (s *Service) Save(ctx context.Context, id *uuid.UUID, in Input) (Template, error) {
	if err := in.Config.Check(); err != nil {
		return Template{}, err
	}
	if in.Name.Empty() {
		return Template{}, httpx.Invalid(httpx.FieldError{Field: "name", Code: "required"})
	}
	if len(in.Config.ImageIDs()) > 0 {
		return Template{}, httpx.Invalid(httpx.FieldError{Field: "config.sections", Code: "not_allowed"})
	}
	t := Template{ID: database.NewID(), Key: in.Key, Category: in.Category, Name: in.Name.Clean(), Description: in.Description.Clean(),
		Config: in.Config, Position: in.Position, Active: in.Active}
	action := "template.created"
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		db := database.Conn(ctx, s.db)
		if id == nil {
			if err := db.Create(&t).Error; err != nil {
				return err
			}
		} else {
			action = "template.updated"
			var old Template
			if err := db.Where("id = ?", *id).Take(&old).Error; err != nil {
				return err
			}
			t.ID, t.CreatedAt = old.ID, old.CreatedAt
			if err := db.Save(&t).Error; err != nil {
				return err
			}
		}
		var active int64
		if err := db.Model(&Template{}).Where("active").Count(&active).Error; err != nil {
			return err
		}
		if active == 0 {
			return errLast
		}
		return s.audit.Record(ctx, audit.Entry{Action: action, TargetType: "template", TargetID: t.ID, Metadata: map[string]any{"key": t.Key}})
	})
	if database.IsUniqueViolation(err, "templates_key_key") {
		err = errKeyTaken
	}
	return t, err
}
