package subscriptions

import (
	"context"

	"github.com/google/uuid"

	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
)

var (
	errEvents    = httpx.Conflict("plan_events", "Your plan does not allow more published events.")
	errMembers   = httpx.Conflict("plan_members", "Your plan does not allow more team members.")
	errStorage   = httpx.Conflict("plan_storage", "The images use all the space of your plan.")
	errAnalytics = httpx.Forbidden("plan_analytics", "Your plan does not include statistics.")
)

// Limits only stop new usage. What an organization already has keeps working after a change of plan.

// Current returns the plan of an organization: its running subscription, or the default plan.
func (s *Service) Current(ctx context.Context, orgID uuid.UUID) (Plan, error) {
	var p Plan
	err := database.Conn(ctx, s.db).Raw(`SELECT p.* FROM subscription_plans p
		LEFT JOIN subscriptions s ON s.plan_id = p.id AND s.organization_id = ? AND s.ended_at IS NULL AND (s.ends_at IS NULL OR s.ends_at > ?)
		WHERE s.id IS NOT NULL OR p.is_default ORDER BY (s.id IS NOT NULL) DESC LIMIT 1`, orgID, s.now()).Take(&p).Error
	return p, err
}

// AllowEvent refuses to publish one more event. The caller is in a transaction.
func (s *Service) AllowEvent(ctx context.Context, orgID uuid.UUID) error {
	return s.allow(ctx, orgID, func(p Plan) *int { return p.MaxPublishedEvents }, s.publishedEvents, 1, errEvents)
}

// AllowInvitation refuses one more invitation. Pending ones count, or a team could invite without end.
func (s *Service) AllowInvitation(ctx context.Context, orgID uuid.UUID) error {
	return s.allow(ctx, orgID, func(p Plan) *int { return p.MaxMembers }, s.membersAndInvited, 1, errMembers)
}

// AllowMember refuses one more member.
func (s *Service) AllowMember(ctx context.Context, orgID uuid.UUID) error {
	return s.allow(ctx, orgID, func(p Plan) *int { return p.MaxMembers }, s.members, 1, errMembers)
}

// AllowStorage refuses a file that does not fit.
func (s *Service) AllowStorage(ctx context.Context, orgID uuid.UUID, size int64) error {
	return s.allow(ctx, orgID, func(p Plan) *int {
		if p.MaxStorageMB == nil {
			return nil
		}
		bytes := *p.MaxStorageMB * 1_000_000
		return &bytes
	}, s.storage, size, errStorage)
}

// allow locks the organization, so that two requests cannot both take the last place.
func (s *Service) allow(ctx context.Context, orgID uuid.UUID, limit func(Plan) *int,
	used func(context.Context, uuid.UUID) (int64, error), more int64, refusal error) error {
	if _, err := s.orgs.Lock(ctx, orgID); err != nil {
		return err
	}
	plan, err := s.Current(ctx, orgID)
	if err != nil {
		return err
	}
	most := limit(plan)
	if most == nil {
		return nil
	}
	n, err := used(ctx, orgID)
	if err != nil {
		return err
	}
	if n+more > int64(*most) {
		return refusal
	}
	return nil
}

// RequireAnalytics refuses statistics to plans without them.
func (s *Service) RequireAnalytics(ctx context.Context, orgID uuid.UUID) error {
	p, err := s.Current(ctx, orgID)
	if err == nil && !p.Analytics {
		return errAnalytics
	}
	return err
}

func (s *Service) count(ctx context.Context, query string, args ...any) (int64, error) {
	var n int64
	err := database.Conn(ctx, s.db).Raw(query, args...).Scan(&n).Error
	return n, err
}

func (s *Service) publishedEvents(ctx context.Context, orgID uuid.UUID) (int64, error) {
	return s.count(ctx, `SELECT count(*) FROM events WHERE organization_id = ? AND status IN ('published', 'closed') AND ends_at > ?`, orgID, s.now())
}

func (s *Service) members(ctx context.Context, orgID uuid.UUID) (int64, error) {
	return s.count(ctx, `SELECT count(*) FROM organization_members WHERE organization_id = ?`, orgID)
}

func (s *Service) membersAndInvited(ctx context.Context, orgID uuid.UUID) (int64, error) {
	return s.count(ctx, `SELECT (SELECT count(*) FROM organization_members WHERE organization_id = ?) +
		(SELECT count(*) FROM organization_invitations WHERE organization_id = ? AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at > ?)`,
		orgID, orgID, s.now())
}

func (s *Service) storage(ctx context.Context, orgID uuid.UUID) (int64, error) {
	return s.count(ctx, `SELECT coalesce(sum(size_bytes), 0) FROM event_images WHERE organization_id = ?`, orgID)
}

func (s *Service) usage(ctx context.Context, orgID uuid.UUID) (Usage, error) {
	var u Usage
	events, err := s.publishedEvents(ctx, orgID)
	if err != nil {
		return u, err
	}
	members, err := s.membersAndInvited(ctx, orgID)
	if err != nil {
		return u, err
	}
	fullest, err := s.count(ctx, `SELECT coalesce(max(seats_reserved), 0) FROM events
		WHERE organization_id = ? AND status IN ('published', 'closed') AND ends_at > ?`, orgID, s.now())
	if err != nil {
		return u, err
	}
	bytes, err := s.storage(ctx, orgID)
	return Usage{PublishedEvents: int(events), Members: int(members), Registrations: int(fullest), StorageBytes: bytes}, err
}
