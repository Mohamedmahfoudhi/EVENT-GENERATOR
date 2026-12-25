package events

import (
	"net/url"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/files"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
)

type CreateRequest struct {
	Title         string    `json:"title" validate:"required,notblank,max=160"`
	DefaultLocale string    `json:"default_locale" validate:"required,oneof=en fr ar"`
	Category      string    `json:"category" validate:"required,oneof=seminar conference training workshop networking corporate public forum"`
	VenueType     string    `json:"venue_type" validate:"required,oneof=in_person online hybrid"`
	StartsAt      time.Time `json:"starts_at" validate:"required"`
	EndsAt        time.Time `json:"ends_at" validate:"required,gtfield=StartsAt"`
	TimeZone      string    `json:"time_zone" validate:"required,timezone"`
	// TemplateID chooses the first design of the page. Without it, the first template is used.
	TemplateID *uuid.UUID `json:"template_id"`
}

// UpdateRequest replaces the editable fields. The slug and the status have their own endpoints.
type UpdateRequest struct {
	DefaultLocale string                 `json:"default_locale" validate:"required,oneof=en fr ar"`
	Translations  map[string]Translation `json:"translations" validate:"required,min=1,dive,keys,oneof=en fr ar,endkeys"`
	Category      string                 `json:"category" validate:"required,oneof=seminar conference training workshop networking corporate public forum"`
	Visibility    string                 `json:"visibility" validate:"required,oneof=public unlisted private"`
	VenueType     string                 `json:"venue_type" validate:"required,oneof=in_person online hybrid"`
	VenueName     string                 `json:"venue_name" validate:"max=160"`
	VenueAddress  string                 `json:"venue_address" validate:"max=200"`
	VenueCity     string                 `json:"venue_city" validate:"max=100"`
	OnlineURL     string                 `json:"online_url" validate:"omitempty,http_url,max=500"`
	StartsAt      time.Time              `json:"starts_at" validate:"required"`
	EndsAt        time.Time              `json:"ends_at" validate:"required,gtfield=StartsAt"`
	TimeZone      string                 `json:"time_zone" validate:"required,timezone"`
	Capacity      *int                   `json:"capacity" validate:"omitempty,min=1,max=1000000"`
	CoverImageID  *uuid.UUID             `json:"cover_image_id"`
}

type StatusRequest struct {
	Status Status `json:"status" validate:"required,oneof=published closed completed cancelled"`
}

type SlugRequest struct {
	Slug string `json:"slug" validate:"required,max=80"`
}

type SlugCheckResponse struct {
	Slug      string `json:"slug"`
	Available bool   `json:"available"`
	// Reason is "invalid", "reserved" or "taken".
	Reason     string `json:"reason,omitempty"`
	Suggestion string `json:"suggestion,omitempty"`
}

type PublicURLResponse struct {
	URL       string `json:"url"`
	Slug      string `json:"slug"`
	Reachable bool   `json:"reachable"`
}

type AssignmentsRequest struct {
	MemberIDs []uuid.UUID `json:"member_ids" validate:"max=200,unique"`
}

type AssigneeResponse struct {
	MemberID uuid.UUID `json:"member_id"`
	FullName string    `json:"full_name"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
}

type ImageResponse struct {
	ID  uuid.UUID `json:"id"`
	URL string    `json:"url"`
}

func newImage(i *Image) *ImageResponse {
	if i == nil {
		return nil
	}
	return &ImageResponse{i.ID, files.URL(i.Key)}
}

type Response struct {
	ID             uuid.UUID              `json:"id"`
	OrganizationID uuid.UUID              `json:"organization_id"`
	Slug           string                 `json:"slug"`
	PublicURL      string                 `json:"public_url"`
	Status         Status                 `json:"status"`
	Visibility     string                 `json:"visibility"`
	Category       string                 `json:"category"`
	DefaultLocale  string                 `json:"default_locale"`
	Translations   map[string]Translation `json:"translations"`
	VenueType      string                 `json:"venue_type"`
	VenueName      string                 `json:"venue_name"`
	VenueAddress   string                 `json:"venue_address"`
	VenueCity      string                 `json:"venue_city"`
	OnlineURL      string                 `json:"online_url"`
	StartsAt       time.Time              `json:"starts_at"`
	EndsAt         time.Time              `json:"ends_at"`
	TimeZone       string                 `json:"time_zone"`
	Capacity       *int                   `json:"capacity"`
	SeatsReserved  int                    `json:"seats_reserved"`
	Cover          *ImageResponse         `json:"cover"`
	PublishedAt    *time.Time             `json:"published_at"`
	CreatedAt      time.Time              `json:"created_at"`
	// Missing lists what a draft needs before it can be published.
	Missing []httpx.FieldError `json:"missing"`
}

func byLocale(list []Translation) map[string]Translation {
	m := map[string]Translation{}
	for _, t := range list {
		m[t.Locale] = t
	}
	return m
}

func (s *Service) response(e Event) Response {
	missing := []httpx.FieldError{}
	if e.Status == Draft {
		missing = append(missing, s.missing(e)...)
	}
	return Response{
		ID: e.ID, OrganizationID: e.OrganizationID, Slug: e.Slug, PublicURL: s.PublicURL(e), Status: e.Status,
		Visibility: e.Visibility, Category: e.Category, DefaultLocale: e.DefaultLocale, Translations: byLocale(e.Translations),
		VenueType: e.VenueType, VenueName: e.VenueName, VenueAddress: e.VenueAddress, VenueCity: e.VenueCity, OnlineURL: e.OnlineURL,
		StartsAt: e.StartsAt, EndsAt: e.EndsAt, TimeZone: e.TimeZone, Capacity: e.Capacity, SeatsReserved: e.SeatsReserved, Cover: newImage(e.Cover),
		PublishedAt: e.PublishedAt, CreatedAt: e.CreatedAt, Missing: missing,
	}
}

// PublicURL includes the access key of a private event, without which the page does not open.
// More parameters can be added as pairs of names and values.
func (s *Service) PublicURL(e Event, params ...string) string {
	q := url.Values{}
	if e.Visibility == VisibilityPrivate {
		q.Set("key", e.AccessKey)
	}
	for i := 0; i+1 < len(params); i += 2 {
		q.Set(params[i], params[i+1])
	}
	u := s.appURL + "/e/" + e.Slug
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return u
}

// ProgramRequest replaces the whole program. Sessions point to speakers by their index in the list.
type ProgramRequest struct {
	Speakers []SpeakerInput `json:"speakers" validate:"max=100,dive"`
	Sessions []SessionInput `json:"sessions" validate:"max=200,dive"`
	Sponsors []SponsorInput `json:"sponsors" validate:"max=100,dive"`
}

type SpeakerInput struct {
	Name     string     `json:"name" validate:"required,notblank,max=120"`
	Headline i18n.Text  `json:"headline" validate:"loc=160"`
	Bio      i18n.Text  `json:"bio" validate:"loc=2000"`
	PhotoID  *uuid.UUID `json:"photo_id"`
}

type SessionInput struct {
	StartsAt    time.Time `json:"starts_at" validate:"required"`
	EndsAt      time.Time `json:"ends_at" validate:"required,gtfield=StartsAt"`
	Title       i18n.Text `json:"title" validate:"required,min=1,loc=200"`
	Description i18n.Text `json:"description" validate:"loc=2000"`
	Room        string    `json:"room" validate:"max=100"`
	Speakers    []int     `json:"speakers" validate:"max=20,unique,dive,min=0"`
}

type SponsorInput struct {
	Name    string     `json:"name" validate:"required,notblank,max=120"`
	Website string     `json:"website" validate:"omitempty,http_url,max=300"`
	LogoID  *uuid.UUID `json:"logo_id"`
}

type ProgramResponse struct {
	Speakers []SpeakerResponse `json:"speakers"`
	Sessions []SessionResponse `json:"sessions"`
	Sponsors []SponsorResponse `json:"sponsors"`
}

type SpeakerResponse struct {
	Name     string         `json:"name"`
	Headline i18n.Text      `json:"headline"`
	Bio      i18n.Text      `json:"bio"`
	Photo    *ImageResponse `json:"photo"`
}

type SessionResponse struct {
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Title       i18n.Text `json:"title"`
	Description i18n.Text `json:"description"`
	Room        string    `json:"room"`
	Speakers    []int     `json:"speakers"`
}

type SponsorResponse struct {
	Name    string         `json:"name"`
	Website string         `json:"website"`
	Logo    *ImageResponse `json:"logo"`
}

func newProgram(p Program) ProgramResponse {
	out := ProgramResponse{Speakers: []SpeakerResponse{}, Sessions: []SessionResponse{}, Sponsors: []SponsorResponse{}}
	index := map[uuid.UUID]int{}
	for i, s := range p.Speakers {
		index[s.ID] = i
		out.Speakers = append(out.Speakers, SpeakerResponse{s.Name, s.Headline, s.Bio, newImage(s.Photo)})
	}
	for _, s := range p.Sessions {
		r := SessionResponse{StartsAt: s.StartsAt, EndsAt: s.EndsAt, Title: s.Title, Description: s.Description, Room: s.Room, Speakers: []int{}}
		for _, sp := range s.Speakers {
			r.Speakers = append(r.Speakers, index[sp.ID])
		}
		out.Sessions = append(out.Sessions, r)
	}
	for _, s := range p.Sponsors {
		out.Sponsors = append(out.Sponsors, SponsorResponse{s.Name, s.Website, newImage(s.Logo)})
	}
	return out
}

type OrganizerResponse struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Website     string `json:"website"`
	LogoURL     string `json:"logo_url"`
}

// PublicSummary is an event in the public list.
type PublicSummary struct {
	Slug          string                 `json:"slug"`
	Status        Status                 `json:"status"`
	Category      string                 `json:"category"`
	DefaultLocale string                 `json:"default_locale"`
	Translations  map[string]Translation `json:"translations"`
	VenueType     string                 `json:"venue_type"`
	VenueName     string                 `json:"venue_name"`
	VenueAddress  string                 `json:"venue_address"`
	VenueCity     string                 `json:"venue_city"`
	StartsAt      time.Time              `json:"starts_at"`
	EndsAt        time.Time              `json:"ends_at"`
	TimeZone      string                 `json:"time_zone"`
	Cover         *ImageResponse         `json:"cover"`
}

// PublicResponse is everything the public website shows. It never contains the online meeting link,
// which is only sent to participants.
type PublicResponse struct {
	PublicSummary
	Indexable bool              `json:"indexable"`
	Organizer OrganizerResponse `json:"organizer"`
	Program   ProgramResponse   `json:"program"`
}

func newPublicSummary(e Event) PublicSummary {
	return PublicSummary{Slug: e.Slug, Status: e.Status, Category: e.Category, DefaultLocale: e.DefaultLocale,
		Translations: byLocale(e.Translations), VenueType: e.VenueType, VenueName: e.VenueName, VenueAddress: e.VenueAddress,
		VenueCity: e.VenueCity, StartsAt: e.StartsAt, EndsAt: e.EndsAt, TimeZone: e.TimeZone, Cover: newImage(e.Cover)}
}
