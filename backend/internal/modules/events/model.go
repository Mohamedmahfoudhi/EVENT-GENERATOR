// Package events manages events, their program, their public address and their life cycle.
package events

import (
	"time"

	"github.com/google/uuid"

	"instantevent/internal/platform/i18n"
)

type Status string

const (
	Draft     Status = "draft"
	Published Status = "published"
	Closed    Status = "closed" // still visible, registrations are over
	Completed Status = "completed"
	Cancelled Status = "cancelled"
)

const (
	VisibilityPublic   = "public"
	VisibilityUnlisted = "unlisted" // reachable by link, not listed nor indexed
	VisibilityPrivate  = "private"  // reachable with the access key only
)

const (
	InPerson = "in_person"
	Online   = "online"
	Hybrid   = "hybrid"
)

type Event struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Slug           string
	Status         Status
	Visibility     string
	AccessKey      string
	Category       string
	DefaultLocale  string
	VenueType      string
	VenueName      string
	VenueAddress   string
	VenueCity      string
	OnlineURL      string
	StartsAt       time.Time
	EndsAt         time.Time
	TimeZone       string
	Capacity       *int
	SeatsReserved  int
	CoverImageID   *uuid.UUID
	PublishedAt    *time.Time
	CreatedBy      *uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time

	Translations []Translation `gorm:"foreignKey:EventID"`
	Cover        *Image        `gorm:"foreignKey:CoverImageID"`
}

// SeatsLeft returns the free places, and whether the event has a limit at all.
func (e Event) SeatsLeft() (left int, limited bool) {
	if e.Capacity == nil {
		return 0, false
	}
	return max(0, *e.Capacity-e.SeatsReserved), true
}

// Text returns the translation for a locale, or the one in the default language.
func (e Event) Text(locale string) Translation {
	var fallback Translation
	for _, t := range e.Translations {
		if t.Locale == locale {
			return t
		}
		if t.Locale == e.DefaultLocale {
			fallback = t
		}
	}
	return fallback
}

type Translation struct {
	EventID        uuid.UUID `gorm:"primaryKey" json:"-"`
	Locale         string    `gorm:"primaryKey" json:"-"`
	Title          string    `json:"title" validate:"required,notblank,max=160"`
	Summary        string    `json:"summary" validate:"max=300"`
	Description    string    `json:"description" validate:"max=10000"`
	SEOTitle       string    `gorm:"column:seo_title" json:"seo_title" validate:"max=70"`
	SEODescription string    `gorm:"column:seo_description" json:"seo_description" validate:"max=170"`
}

func (Translation) TableName() string { return "event_translations" }

type Image struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	EventID        uuid.UUID
	Key            string
	SizeBytes      int64
	CreatedAt      time.Time
}

func (Image) TableName() string { return "event_images" }

type Speaker struct {
	ID       uuid.UUID
	EventID  uuid.UUID
	Position int
	Name     string
	Headline i18n.Text
	Bio      i18n.Text
	PhotoID  *uuid.UUID
	Photo    *Image `gorm:"foreignKey:PhotoID"`
}

func (Speaker) TableName() string { return "event_speakers" }

type Session struct {
	ID          uuid.UUID
	EventID     uuid.UUID
	Position    int
	StartsAt    time.Time
	EndsAt      time.Time
	Title       i18n.Text
	Description i18n.Text
	Room        string
	Speakers    []Speaker `gorm:"many2many:event_session_speakers;joinForeignKey:session_id;joinReferences:speaker_id"`
}

func (Session) TableName() string { return "event_sessions" }

type Sponsor struct {
	ID       uuid.UUID
	EventID  uuid.UUID
	Position int
	Name     string
	Website  string
	LogoID   *uuid.UUID
	Logo     *Image `gorm:"foreignKey:LogoID"`
}

func (Sponsor) TableName() string { return "event_sponsors" }

type Program struct {
	Speakers []Speaker
	Sessions []Session
	Sponsors []Sponsor
}
