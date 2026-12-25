package members

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/modules/users"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
	"instantevent/internal/platform/ratelimit"
	"instantevent/internal/platform/security"
)

const invitationTTL = 7 * 24 * time.Hour

var (
	errLastAdmin         = httpx.Conflict("last_admin", "An organization needs at least one admin.")
	errAlreadyMember     = httpx.Conflict("already_member", "This person is already in the team.")
	errAlreadyInvited    = httpx.Conflict("already_invited", "This address already has a pending invitation.")
	errInvitationInvalid = httpx.NewError(http.StatusNotFound, "invalid_invitation", "This invitation is invalid or has expired.")
	errWrongAccount      = httpx.Forbidden("invitation_for_another_address", "This invitation was sent to another address.")

	inviteByOrg = ratelimit.Rule{Name: "invite-org", Limit: 50, Window: time.Hour}
)

type Service struct {
	repo    *Repository
	orgs    *organizations.Repository
	roles   *rbac.Repository
	plans   *subscriptions.Service
	users   *users.Repository
	tx      *database.TxManager
	audit   *audit.Recorder
	mail    notifications.Dispatcher
	limiter *ratelimit.Limiter
	now     func() time.Time
}

type Deps struct {
	Repo    *Repository
	Orgs    *organizations.Repository
	Roles   *rbac.Repository
	Plans   *subscriptions.Service
	Users   *users.Repository
	Tx      *database.TxManager
	Audit   *audit.Recorder
	Mail    notifications.Dispatcher
	Limiter *ratelimit.Limiter
}

func NewService(d Deps) *Service {
	return &Service{repo: d.Repo, orgs: d.Orgs, roles: d.Roles, plans: d.Plans, users: d.Users, tx: d.Tx, audit: d.Audit,
		mail: d.Mail, limiter: d.Limiter, now: func() time.Time { return time.Now().UTC() }}
}

// AddFirstAdmin implements organizations.Memberships.
func (s *Service) AddFirstAdmin(ctx context.Context, orgID, userID uuid.UUID) error {
	role, err := s.roles.RoleByKey(ctx, rbac.OrganizationAdmin)
	if err != nil {
		return err
	}
	return s.repo.create(ctx, &Member{ID: database.NewID(), OrganizationID: orgID, UserID: userID, RoleID: role.ID})
}

func (s *Service) List(ctx context.Context, orgID uuid.UUID, p httpx.Pagination) ([]MemberResponse, int64, error) {
	return s.repo.list(ctx, orgID, p.Page, p.PerPage)
}

func (s *Service) ChangeRole(ctx context.Context, orgID, memberID uuid.UUID, key rbac.RoleKey) (MemberResponse, error) {
	var out MemberResponse
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		m, err := s.lockMember(ctx, orgID, memberID)
		if err != nil {
			return err
		}
		if m.Role == key {
			out = m
			return nil
		}
		if err := s.keepOneAdmin(ctx, orgID, m); err != nil {
			return err
		}
		role, err := s.roles.RoleByKey(ctx, key)
		if err != nil {
			return err
		}
		if err := s.repo.setRole(ctx, orgID, memberID, role.ID); err != nil {
			return err
		}
		if err := s.record(ctx, orgID, "member.role_changed", "member", memberID,
			map[string]any{"user_id": m.UserID, "from": m.Role, "to": key}); err != nil {
			return err
		}
		out = m
		out.Role = key
		return nil
	})
	return out, err
}

// Remove is used both to remove someone else and to leave the organization.
func (s *Service) Remove(ctx context.Context, orgID, memberID uuid.UUID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		m, err := s.lockMember(ctx, orgID, memberID)
		if err != nil {
			return err
		}
		if err := s.keepOneAdmin(ctx, orgID, m); err != nil {
			return err
		}
		if err := s.repo.delete(ctx, orgID, memberID); err != nil {
			return err
		}
		return s.record(ctx, orgID, "member.removed", "member", memberID, map[string]any{"user_id": m.UserID, "role": m.Role})
	})
}

// lockMember serializes team changes, so that two admins cannot remove each other at the same time.
func (s *Service) lockMember(ctx context.Context, orgID, memberID uuid.UUID) (MemberResponse, error) {
	if _, err := s.orgs.Lock(ctx, orgID); err != nil {
		return MemberResponse{}, notFound(err)
	}
	m, err := s.repo.member(ctx, orgID, memberID)
	return m, notFound(err)
}

func (s *Service) keepOneAdmin(ctx context.Context, orgID uuid.UUID, leaving MemberResponse) error {
	if leaving.Role != rbac.OrganizationAdmin {
		return nil
	}
	u, err := s.users.ByID(ctx, leaving.UserID)
	if err != nil {
		return err
	}
	n, err := s.repo.countActiveAdmins(ctx, orgID)
	if err != nil {
		return err
	}
	if u.Status == users.StatusActive {
		n--
	}
	if n < 1 {
		return errLastAdmin
	}
	return nil
}

func (s *Service) Invite(ctx context.Context, orgID uuid.UUID, in InviteRequest) (InvitationResponse, error) {
	if err := s.limitInvites(ctx, orgID); err != nil {
		return InvitationResponse{}, err
	}
	email := users.NormalizeEmail(in.Email)
	token, hash, err := security.NewToken()
	if err != nil {
		return InvitationResponse{}, err
	}
	now := s.now()
	p, _ := identity.PrincipalFrom(ctx)
	inv := Invitation{ID: database.NewID(), OrganizationID: orgID, Email: email, TokenHash: hash, InvitedBy: &p.UserID,
		CreatedAt: now, ExpiresAt: now.Add(invitationTTL)}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		member, err := s.repo.emailIsMember(ctx, orgID, email)
		if err != nil {
			return err
		}
		if member {
			return errAlreadyMember
		}
		role, err := s.roles.RoleByKey(ctx, in.Role)
		if err != nil {
			return err
		}
		inv.RoleID = role.ID
		if err := s.repo.revokeExpired(ctx, orgID, email, now); err != nil {
			return err
		}
		if err := s.plans.AllowInvitation(ctx, orgID); err != nil {
			return err
		}
		if err := s.repo.createInvitation(ctx, &inv); err != nil {
			return err
		}
		return s.record(ctx, orgID, "invitation.created", "invitation", inv.ID, map[string]any{"email": email, "role": in.Role})
	})
	if database.IsUniqueViolation(err, invitationConstraint) {
		err = errAlreadyInvited
	}
	if err != nil {
		return InvitationResponse{}, err
	}
	if err := s.sendInvitation(ctx, inv, token); err != nil {
		return InvitationResponse{}, err
	}
	return InvitationResponse{ID: inv.ID, Email: email, Role: in.Role, CreatedAt: now, ExpiresAt: inv.ExpiresAt}, nil
}

// Resend replaces the link, so the previous one stops working.
func (s *Service) Resend(ctx context.Context, orgID, id uuid.UUID) error {
	if err := s.limitInvites(ctx, orgID); err != nil {
		return err
	}
	token, hash, err := security.NewToken()
	if err != nil {
		return err
	}
	var inv Invitation
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if inv, err = s.repo.invitation(ctx, orgID, id); err != nil {
			return notFound(err)
		}
		values := map[string]any{"token_hash": hash, "expires_at": s.now().Add(invitationTTL)}
		if err := s.repo.updatePending(ctx, orgID, id, values); err != nil {
			return notFound(err)
		}
		return s.record(ctx, orgID, "invitation.resent", "invitation", id, nil)
	})
	if err != nil {
		return err
	}
	return s.sendInvitation(ctx, inv, token)
}

func (s *Service) Revoke(ctx context.Context, orgID, id uuid.UUID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.updatePending(ctx, orgID, id, map[string]any{"revoked_at": s.now()}); err != nil {
			return notFound(err)
		}
		return s.record(ctx, orgID, "invitation.revoked", "invitation", id, nil)
	})
}

func (s *Service) Invitations(ctx context.Context, orgID uuid.UUID) ([]InvitationResponse, error) {
	return s.repo.listInvitations(ctx, orgID, s.now())
}

// Preview shows an invitation to whoever holds its token.
func (s *Service) Preview(ctx context.Context, token string) (InvitationPreview, error) {
	i, err := s.repo.openByToken(ctx, security.HashToken(token), s.now(), false)
	if errors.Is(err, database.ErrNotFound) {
		err = errInvitationInvalid
	}
	return InvitationPreview{OrganizationName: i.OrganizationName, Email: i.Email, Role: i.Role, ExpiresAt: i.ExpiresAt}, err
}

// InvitedEmail implements auth.Invitations.
func (s *Service) InvitedEmail(ctx context.Context, token string) (string, error) {
	i, err := s.repo.openByToken(ctx, security.HashToken(token), s.now(), false)
	return i.Email, err
}

// Accept requires the signed-in user to own the invited address, so a forwarded link is useless.
func (s *Service) Accept(ctx context.Context, token string) (uuid.UUID, error) {
	p, _ := identity.PrincipalFrom(ctx)
	var orgID uuid.UUID
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		i, err := s.repo.openByToken(ctx, security.HashToken(token), s.now(), true)
		if errors.Is(err, database.ErrNotFound) {
			return errInvitationInvalid
		}
		if err != nil {
			return err
		}
		if users.NormalizeEmail(p.Email) != i.Email {
			return errWrongAccount
		}
		orgID = i.OrganizationID
		if err := s.plans.AllowMember(ctx, orgID); err != nil {
			return err
		}
		m := Member{ID: database.NewID(), OrganizationID: orgID, UserID: p.UserID, RoleID: i.RoleID}
		if err := s.repo.create(ctx, &m); err != nil {
			return err
		}
		if err := s.repo.updatePending(ctx, orgID, i.ID, map[string]any{"accepted_at": s.now()}); err != nil {
			return err
		}
		return s.record(ctx, orgID, "invitation.accepted", "member", m.ID, map[string]any{"role": i.Role})
	})
	if database.IsUniqueViolation(err, memberConstraint) {
		err = errAlreadyMember
	}
	return orgID, err
}

func (s *Service) sendInvitation(ctx context.Context, i Invitation, token string) error {
	p, _ := identity.PrincipalFrom(ctx)
	inviter, err := s.users.ByID(ctx, p.UserID)
	if err != nil {
		return err
	}
	org, err := s.orgs.ByID(ctx, i.OrganizationID)
	if err != nil {
		return err
	}
	return s.mail.Dispatch(ctx, notifications.Email{
		To: i.Email, Locale: inviter.Locale, Template: notifications.Invitation,
		Path: "/invitations/accept?token=" + url.QueryEscape(token),
		Data: map[string]string{"organization": org.Name, "inviter": inviter.FullName},
	})
}

// limitInvites stops an organization from being used to send bulk email.
func (s *Service) limitInvites(ctx context.Context, orgID uuid.UUID) error {
	ok, retry, err := s.limiter.Allow(ctx, inviteByOrg, orgID.String())
	if err != nil {
		return errors.Join(httpx.ErrUnavailable, err)
	}
	if !ok {
		return httpx.TooManyRequests(retry)
	}
	return nil
}

func (s *Service) record(ctx context.Context, orgID uuid.UUID, action, targetType string, id uuid.UUID, meta map[string]any) error {
	return s.audit.Record(ctx, audit.Entry{OrganizationID: orgID, Action: action, TargetType: targetType, TargetID: id, Metadata: meta})
}

func notFound(err error) error {
	if errors.Is(err, database.ErrNotFound) {
		return httpx.ErrNotFound
	}
	return err
}
