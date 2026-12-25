package events

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // time zones are validated, and the container image has no zone database

	"github.com/google/uuid"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/files"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/images"
	"instantevent/internal/platform/security"
	"instantevent/internal/platform/storage"
)

const imageSide = 2000

var (
	errTransition   = httpx.Conflict("invalid_transition", "The event cannot move to this status.")
	errOver         = httpx.Conflict("event_over", "This event is over or cancelled and cannot be changed.")
	errNotDraft     = httpx.Conflict("event_not_draft", "Only a draft can be deleted. Cancel the event instead.")
	errSlugTaken    = httpx.Conflict("slug_taken", "This address is already used.")
	errForeignImage = httpx.BadRequest("unknown_image", "An image does not belong to this event.")
)

// transitions lists the statuses reachable from each status.
var transitions = map[Status][]Status{
	Draft:     {Published},
	Published: {Closed, Completed, Cancelled},
	Closed:    {Published, Completed, Cancelled},
}

func canMove(from, to Status) bool { return slices.Contains(transitions[from], to) }

// Pages gives a new event its design.
type Pages interface {
	Attach(ctx context.Context, eventID uuid.UUID, templateID *uuid.UUID) error
}

type Service struct {
	repo    *Repository
	pages   Pages
	plans   *subscriptions.Service
	orgs    *organizations.Repository
	tx      *database.TxManager
	audit   *audit.Recorder
	storage storage.Storage
	appURL  string
	now     func() time.Time
	// onCancel runs in the transaction that cancels an event.
	onCancel func(ctx context.Context, eventID uuid.UUID) error
}

type Deps struct {
	Repo    *Repository
	Pages   Pages
	Plans   *subscriptions.Service
	Orgs    *organizations.Repository
	Tx      *database.TxManager
	Audit   *audit.Recorder
	Storage storage.Storage
	AppURL  string
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, pages: d.Pages, plans: d.Plans, orgs: d.Orgs, tx: d.Tx, audit: d.Audit, storage: d.Storage, appURL: d.AppURL,
		now: func() time.Time { return time.Now().UTC() }}
}

// OnCancel lets the bookings react to a cancelled event without a dependency in both directions.
func (s *Service) OnCancel(fn func(ctx context.Context, eventID uuid.UUID) error) { s.onCancel = fn }

// Create makes a draft with a slug based on the title, and assigns it to its creator.
func (s *Service) Create(ctx context.Context, a rbac.Access, in CreateRequest) (Event, error) {
	key, _, err := security.NewToken()
	if err != nil {
		return Event{}, err
	}
	title := strings.TrimSpace(in.Title)
	e := Event{
		ID: database.NewID(), OrganizationID: a.OrganizationID, Slug: Slugify(title), Status: Draft,
		Visibility: VisibilityPublic, AccessKey: key[:22], Category: in.Category, DefaultLocale: in.DefaultLocale,
		VenueType: in.VenueType, StartsAt: in.StartsAt, EndsAt: in.EndsAt, TimeZone: in.TimeZone, CreatedBy: &a.UserID,
		Translations: []Translation{{Locale: in.DefaultLocale, Title: title}},
	}
	if owner, err := s.repo.slugOwner(ctx, e.Slug); err != nil {
		return Event{}, err
	} else if owner != uuid.Nil {
		e.Slug = withSuffix(e.Slug)
	}
	err = s.insert(ctx, a, &e, in.TemplateID)
	if errors.Is(err, errSlugTaken) || database.IsUniqueViolation(err, "events_slug_key") {
		// Another event took the slug at the same moment. A random suffix settles it.
		e.Slug = withSuffix(e.Slug)
		err = s.insert(ctx, a, &e, in.TemplateID)
	}
	return e, err
}

func (s *Service) insert(ctx context.Context, a rbac.Access, e *Event, templateID *uuid.UUID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.create(ctx, e); err != nil {
			return err
		}
		if ok, err := s.repo.claimSlug(ctx, e.Slug, e.ID); err != nil {
			return err
		} else if !ok {
			return errSlugTaken
		}
		if _, err := s.repo.assign(ctx, e.ID, []uuid.UUID{a.MemberID}); err != nil {
			return err
		}
		if err := s.pages.Attach(ctx, e.ID, templateID); err != nil {
			return err
		}
		return s.record(ctx, *e, "event.created", nil)
	})
}

func (s *Service) List(ctx context.Context, a rbac.Access, f Filter) ([]Response, int64, error) {
	f.OrganizationID = a.OrganizationID
	if !a.Can(rbac.EventsAll) {
		f.MemberID = &a.MemberID
	}
	list, total, err := s.repo.list(ctx, f)
	out := make([]Response, len(list))
	for i, e := range list {
		out[i] = s.response(e)
	}
	return out, total, err
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, in UpdateRequest) (Event, error) {
	if _, ok := in.Translations[in.DefaultLocale]; !ok {
		return Event{}, httpx.Invalid(httpx.FieldError{Field: "translations." + in.DefaultLocale + ".title", Code: "required"})
	}
	var texts []Translation
	for locale, t := range in.Translations {
		t.Locale = locale
		for _, f := range []*string{&t.Title, &t.Summary, &t.Description, &t.SEOTitle, &t.SEODescription} {
			*f = strings.TrimSpace(*f)
		}
		texts = append(texts, t)
	}
	trim := strings.TrimSpace
	return s.Change(ctx, id, "event.updated", func(ctx context.Context, e Event) error {
		if err := s.CheckImages(ctx, id, in.CoverImageID); err != nil {
			return err
		}
		next := e
		next.DefaultLocale, next.Translations = in.DefaultLocale, texts
		next.VenueType, next.VenueName, next.VenueCity, next.OnlineURL = in.VenueType, trim(in.VenueName), trim(in.VenueCity), in.OnlineURL
		next.StartsAt, next.EndsAt = in.StartsAt, in.EndsAt
		if in.Capacity != nil && *in.Capacity < e.SeatsReserved {
			return httpx.Invalid(httpx.FieldError{Field: "capacity", Code: "below_reserved"})
		}
		if e.Status != Draft {
			// A public event must stay complete.
			if fields := s.missing(next); len(fields) > 0 {
				return httpx.Invalid(fields...)
			}
		}
		if err := s.repo.replaceTranslations(ctx, id, texts); err != nil {
			return err
		}
		return s.repo.update(ctx, id, map[string]any{
			"default_locale": in.DefaultLocale, "category": in.Category, "visibility": in.Visibility, "venue_type": in.VenueType,
			"venue_name": trim(in.VenueName), "venue_address": trim(in.VenueAddress), "venue_city": trim(in.VenueCity),
			"online_url": trim(in.OnlineURL), "starts_at": in.StartsAt, "ends_at": in.EndsAt, "time_zone": in.TimeZone,
			"capacity": in.Capacity, "cover_image_id": in.CoverImageID,
		})
	})
}

// missing lists what an event needs before the public can see it.
func (s *Service) missing(e Event) []httpx.FieldError {
	var out []httpx.FieldError
	need := func(ok bool, field, code string) {
		if !ok {
			out = append(out, httpx.FieldError{Field: field, Code: code})
		}
	}
	need(e.Text(e.DefaultLocale).Title != "", "title", "required")
	need(e.EndsAt.After(s.now()), "ends_at", "future")
	if e.VenueType != Online {
		need(e.VenueName != "", "venue_name", "required")
		need(e.VenueCity != "", "venue_city", "required")
	}
	if e.VenueType != InPerson {
		need(e.OnlineURL != "", "online_url", "required")
	}
	return out
}

func (s *Service) SetStatus(ctx context.Context, id uuid.UUID, to Status) (Event, error) {
	var out Event
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		e, err := s.repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if !canMove(e.Status, to) {
			return errTransition
		}
		values := map[string]any{"status": to}
		if to == Published {
			if fields := s.missing(e); len(fields) > 0 {
				err := httpx.Conflict("event_not_ready", "Some information is missing before the event can be published.")
				err.Fields = fields
				return err
			}
			// A closed event already counts, so it can always open again.
			if e.Status == Draft {
				if err := s.plans.AllowEvent(ctx, e.OrganizationID); err != nil {
					return err
				}
			}
			if e.PublishedAt == nil {
				values["published_at"] = s.now()
			}
		}
		if err := s.repo.update(ctx, id, values); err != nil {
			return err
		}
		if to == Cancelled && s.onCancel != nil {
			if err := s.onCancel(ctx, id); err != nil {
				return err
			}
		}
		if err := s.record(ctx, e, "event.status_changed", map[string]any{"from": e.Status, "to": to}); err != nil {
			return err
		}
		out, err = s.repo.ByID(ctx, id)
		return err
	})
	return out, err
}

func (s *Service) CheckSlug(ctx context.Context, e Event, slug string) (SlugCheckResponse, error) {
	out := SlugCheckResponse{Slug: slug, Reason: slugProblem(slug)}
	if out.Reason == "" {
		owner, err := s.repo.slugOwner(ctx, slug)
		if err != nil {
			return out, err
		}
		if owner != uuid.Nil && owner != e.ID {
			out.Reason = "taken"
		}
	}
	out.Available = out.Reason == ""
	if !out.Available {
		out.Suggestion = Slugify(slug)
		if out.Reason == "taken" {
			out.Suggestion = withSuffix(slug)
		}
	}
	return out, nil
}

// SetSlug changes the address. The old one keeps working and redirects.
func (s *Service) SetSlug(ctx context.Context, id uuid.UUID, slug string) (Event, error) {
	if p := slugProblem(slug); p != "" {
		return Event{}, httpx.Invalid(httpx.FieldError{Field: "slug", Code: "slug_" + p})
	}
	var out Event
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		e, err := s.repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if out = e; e.Slug == slug {
			return nil
		}
		if ok, err := s.repo.claimSlug(ctx, slug, id); err != nil {
			return err
		} else if !ok {
			return errSlugTaken
		}
		if err := s.repo.update(ctx, id, map[string]any{"slug": slug}); err != nil {
			return err
		}
		out.Slug = slug
		return s.record(ctx, e, "event.slug_changed", map[string]any{"from": e.Slug, "to": slug})
	})
	return out, err
}

// Delete removes a draft and its files.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	var keys []string
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		e, err := s.repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if e.Status != Draft {
			return errNotDraft
		}
		if keys, err = s.repo.imageKeys(ctx, id); err != nil {
			return err
		}
		if err := s.record(ctx, e, "event.deleted", map[string]any{"title": e.Text(e.DefaultLocale).Title}); err != nil {
			return err
		}
		return s.repo.delete(ctx, id)
	})
	if err == nil {
		s.discard(ctx, keys)
	}
	return err
}

func (s *Service) Assignees(ctx context.Context, id uuid.UUID) ([]AssigneeResponse, error) {
	return s.repo.assignees(ctx, id)
}

func (s *Service) SetAssignees(ctx context.Context, e Event, memberIDs []uuid.UUID) ([]AssigneeResponse, error) {
	var out []AssigneeResponse
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.repo.Lock(ctx, e.ID); err != nil {
			return err
		}
		if err := s.repo.clearAssignments(ctx, e.ID); err != nil {
			return err
		}
		n, err := s.repo.assign(ctx, e.ID, memberIDs)
		if err != nil {
			return err
		}
		if n != int64(len(memberIDs)) {
			return httpx.BadRequest("unknown_member", "Someone in the list is not in the team.")
		}
		if err := s.record(ctx, e, "event.assigned", map[string]any{"member_ids": memberIDs}); err != nil {
			return err
		}
		out, err = s.repo.assignees(ctx, e.ID)
		return err
	})
	return out, err
}

func (s *Service) AddImage(ctx context.Context, e Event, upload []byte) (ImageResponse, error) {
	if ended(e) {
		return ImageResponse{}, errOver
	}
	img, err := images.Normalize(upload, imageSide)
	if err != nil {
		return ImageResponse{}, err
	}
	row := Image{ID: database.NewID(), OrganizationID: e.OrganizationID, EventID: e.ID, SizeBytes: int64(len(img.Data))}
	row.Key = "events/" + e.ID.String() + "/images/" + row.ID.String() + "." + img.Ext
	if err := s.storage.Put(ctx, row.Key, img.ContentType, img.Data); err != nil {
		return ImageResponse{}, err
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.plans.AllowStorage(ctx, e.OrganizationID, row.SizeBytes); err != nil {
			return err
		}
		return s.repo.createImage(ctx, &row)
	})
	if err != nil {
		s.discard(ctx, []string{row.Key})
		return ImageResponse{}, err
	}
	return *newImage(&row), nil
}

// Images returns some images of an event, by ID.
func (s *Service) Images(ctx context.Context, eventID uuid.UUID, ids []*uuid.UUID) (map[uuid.UUID]ImageResponse, error) {
	if len(ids) == 0 {
		return map[uuid.UUID]ImageResponse{}, nil
	}
	return s.repo.images(ctx, eventID, ids)
}

// PurgeUnusedImages deletes uploads that were never used or were replaced more than a day ago.
func (s *Service) PurgeUnusedImages(ctx context.Context) (int, error) {
	keys, err := s.repo.deleteUnusedImages(ctx, s.now().Add(-24*time.Hour))
	s.discard(ctx, keys)
	return len(keys), err
}

func (s *Service) Program(ctx context.Context, id uuid.UUID) (ProgramResponse, error) {
	p, err := s.repo.program(ctx, id)
	return newProgram(p), err
}

func (s *Service) SetProgram(ctx context.Context, id uuid.UUID, in ProgramRequest) (ProgramResponse, error) {
	var p Program
	var used []*uuid.UUID
	for i, v := range in.Speakers {
		p.Speakers = append(p.Speakers, Speaker{ID: database.NewID(), EventID: id, Position: i, Name: strings.TrimSpace(v.Name),
			Headline: v.Headline.Clean(), Bio: v.Bio.Clean(), PhotoID: v.PhotoID})
		used = append(used, v.PhotoID)
	}
	for i, v := range in.Sessions {
		session := Session{ID: database.NewID(), EventID: id, Position: i, StartsAt: v.StartsAt, EndsAt: v.EndsAt,
			Title: v.Title.Clean(), Description: v.Description.Clean(), Room: strings.TrimSpace(v.Room)}
		if len(session.Title) == 0 {
			return ProgramResponse{}, httpx.Invalid(httpx.FieldError{Field: "sessions", Code: "required"})
		}
		for _, index := range v.Speakers {
			if index >= len(p.Speakers) {
				return ProgramResponse{}, httpx.Invalid(httpx.FieldError{Field: "sessions", Code: "unknown_speaker"})
			}
			session.Speakers = append(session.Speakers, p.Speakers[index])
		}
		p.Sessions = append(p.Sessions, session)
	}
	slices.SortStableFunc(p.Sessions, func(a, b Session) int { return a.StartsAt.Compare(b.StartsAt) })
	for i := range p.Sessions {
		p.Sessions[i].Position = i
	}
	for i, v := range in.Sponsors {
		p.Sponsors = append(p.Sponsors, Sponsor{ID: database.NewID(), EventID: id, Position: i, Name: strings.TrimSpace(v.Name),
			Website: v.Website, LogoID: v.LogoID})
		used = append(used, v.LogoID)
	}
	_, err := s.Change(ctx, id, "event.program_updated", func(ctx context.Context, _ Event) error {
		if err := s.CheckImages(ctx, id, used...); err != nil {
			return err
		}
		return s.repo.replaceProgram(ctx, id, p)
	})
	if err != nil {
		return ProgramResponse{}, err
	}
	return s.Program(ctx, id)
}

// CheckImages refuses images that do not belong to the event.
func (s *Service) CheckImages(ctx context.Context, eventID uuid.UUID, refs ...*uuid.UUID) error {
	var ids []uuid.UUID
	for _, id := range refs {
		if id != nil {
			ids = append(ids, *id)
		}
	}
	ok, err := s.repo.ownsImages(ctx, eventID, ids)
	if err == nil && !ok {
		err = errForeignImage
	}
	return err
}

func ended(e Event) bool { return e.Status == Completed || e.Status == Cancelled }

// Change locks an event that is still running, applies fn, and records it.
func (s *Service) Change(ctx context.Context, id uuid.UUID, action string, fn func(context.Context, Event) error) (Event, error) {
	var out Event
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		e, err := s.repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if ended(e) {
			return errOver
		}
		if err := fn(ctx, e); err != nil {
			return err
		}
		if err := s.record(ctx, e, action, nil); err != nil {
			return err
		}
		out, err = s.repo.ByID(ctx, id)
		return err
	})
	return out, err
}

// PublicList shows upcoming events that anyone may find.
func (s *Service) PublicList(ctx context.Context, search, category string, p httpx.Pagination) ([]PublicSummary, int64, error) {
	list, total, err := s.repo.listPublic(ctx, search, category, s.now(), p.Page, p.PerPage)
	out := make([]PublicSummary, len(list))
	for i, e := range list {
		out[i] = newPublicSummary(e)
	}
	return out, total, err
}

// FindPublic applies the visibility rules. Every refusal looks the same: the event does not exist.
func (s *Service) FindPublic(ctx context.Context, slug, key string) (Event, error) {
	e, err := s.repo.BySlug(ctx, slug)
	if errors.Is(err, database.ErrNotFound) {
		return e, httpx.ErrNotFound
	}
	if err != nil {
		return e, err
	}
	if e.PublishedAt == nil || (e.Visibility == VisibilityPrivate && !security.Equal(key, e.AccessKey)) {
		return Event{}, httpx.ErrNotFound
	}
	// Suspending an organization takes its pages offline.
	org, err := s.orgs.ByID(ctx, e.OrganizationID)
	if err != nil {
		return Event{}, err
	}
	if org.Status != organizations.StatusActive {
		return Event{}, httpx.ErrNotFound
	}
	return e, nil
}

// Public builds the data of the website. It is also used for previews.
func (s *Service) Public(ctx context.Context, e Event) (PublicResponse, error) {
	summary, organizer, err := s.Summary(ctx, e)
	if err != nil {
		return PublicResponse{}, err
	}
	program, err := s.Program(ctx, e.ID)
	return PublicResponse{
		PublicSummary: summary,
		Indexable:     e.Visibility == VisibilityPublic && (e.Status == Published || e.Status == Closed || e.Status == Completed),
		Organizer:     organizer,
		Program:       program,
	}, err
}

// Summary returns the public facts about an event and its organizer.
func (s *Service) Summary(ctx context.Context, e Event) (PublicSummary, OrganizerResponse, error) {
	org, err := s.orgs.ByID(ctx, e.OrganizationID)
	return newPublicSummary(e), OrganizerResponse{Name: org.Name, Description: org.Description, Email: org.Email,
		Phone: org.Phone, Website: org.Website, LogoURL: files.URL(org.LogoKey)}, err
}

func (s *Service) ByID(ctx context.Context, id uuid.UUID) (Event, error) { return s.repo.ByID(ctx, id) }

// Lock gives the caller exclusive access to the event, its ticket types and its bookings until commit.
// Everything that changes one of them starts here, so they are always locked in the same order.
func (s *Service) Lock(ctx context.Context, id uuid.UUID) (Event, error) { return s.repo.Lock(ctx, id) }

// AddSeats changes the number of places taken. The caller holds the lock.
func (s *Service) AddSeats(ctx context.Context, id uuid.UUID, n int) error {
	return s.repo.addSeats(ctx, id, n)
}

func (s *Service) discard(ctx context.Context, keys []string) {
	for _, key := range keys {
		if err := s.storage.Delete(context.WithoutCancel(ctx), key); err != nil {
			slog.WarnContext(ctx, "orphan file left in storage", "key", key, "error", err)
		}
	}
}

func (s *Service) record(ctx context.Context, e Event, action string, meta map[string]any) error {
	return s.audit.Record(ctx, audit.Entry{OrganizationID: e.OrganizationID, Action: action, TargetType: "event", TargetID: e.ID, Metadata: meta})
}
