package subscriptions

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/notifications"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/settings"
	"instantevent/internal/modules/users"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
	"instantevent/internal/platform/identity"
)

var (
	errUnknownPlan = httpx.BadRequest("unknown_plan", "This plan does not exist or is no longer offered.")
	errSamePlan    = httpx.Conflict("same_plan", "The organization already has this plan.")
	errPending     = httpx.Conflict("request_pending", "A request is already waiting for an answer.")
	errDefault     = httpx.Conflict("default_plan_required", "One plan must be the default. Choose another one as default instead.")
	errPast        = httpx.Invalid(httpx.FieldError{Field: "ends_at", Code: "future"})
)

type Deps struct {
	DB       *gorm.DB
	Tx       *database.TxManager
	Audit    *audit.Recorder
	Orgs     *organizations.Repository
	Mail     notifications.Dispatcher
	Settings *settings.Service
}

type Service struct {
	db       *gorm.DB
	tx       *database.TxManager
	audit    *audit.Recorder
	orgs     *organizations.Repository
	mail     notifications.Dispatcher
	settings *settings.Service
	now      func() time.Time
}

func NewService(d Deps) *Service {
	return &Service{db: d.DB, tx: d.Tx, audit: d.Audit, orgs: d.Orgs, mail: d.Mail, settings: d.Settings,
		now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) Plans(ctx context.Context, all bool) ([]Plan, error) {
	list := []Plan{}
	db := database.Conn(ctx, s.db).Order("position, created_at, id")
	if !all {
		db = db.Where("active")
	}
	return list, db.Find(&list).Error
}

func (s *Service) plan(ctx context.Context, id uuid.UUID) (Plan, error) {
	var p Plan
	err := database.Conn(ctx, s.db).Where("id = ?", id).Take(&p).Error
	return p, err
}

// SavePlan creates a plan when id is nil, or replaces it. New limits apply at once to everyone who has the plan.
func (s *Service) SavePlan(ctx context.Context, id *uuid.UUID, in PlanInput) (Plan, error) {
	if in.Name.Empty() {
		return Plan{}, httpx.Invalid(httpx.FieldError{Field: "name", Code: "required"})
	}
	p := Plan{ID: database.NewID(), CreatedAt: s.now()}
	action := "plan.created"
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if id != nil {
			old, err := s.plan(ctx, *id)
			if errors.Is(err, database.ErrNotFound) {
				return httpx.ErrNotFound
			}
			if err != nil {
				return err
			}
			if old.IsDefault && !in.IsDefault {
				return errDefault
			}
			p, action = old, "plan.updated"
		}
		p.Name, p.Description, p.PriceMillimes, p.Limits = in.Name.Clean(), in.Description.Clean(), in.PriceMillimes, in.Limits
		p.Position, p.Active, p.IsDefault, p.UpdatedAt = in.Position, in.Active, in.IsDefault, s.now()
		db := database.Conn(ctx, s.db)
		if p.IsDefault {
			if err := db.Exec("UPDATE subscription_plans SET is_default = false WHERE is_default AND id <> ?", p.ID).Error; err != nil {
				return err
			}
		}
		if err := db.Save(&p).Error; err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{Action: action, TargetType: "plan", TargetID: p.ID, Metadata: map[string]any{"plan": p}})
	})
	return p, err
}

// Overview is what an organization sees of its subscription.
func (s *Service) Overview(ctx context.Context, orgID uuid.UUID) (Overview, error) {
	var out Overview
	var err error
	if out.Plan, err = s.Current(ctx, orgID); err != nil {
		return out, err
	}
	if out.Usage, err = s.usage(ctx, orgID); err != nil {
		return out, err
	}
	if out.Offered, err = s.Plans(ctx, false); err != nil {
		return out, err
	}
	db := database.Conn(ctx, s.db)
	var running []Subscription
	if err := db.Where("organization_id = ? AND ended_at IS NULL AND (ends_at IS NULL OR ends_at > ?)", orgID, s.now()).Find(&running).Error; err != nil {
		return out, err
	}
	if len(running) > 0 {
		out.Since, out.EndsAt = &running[0].CreatedAt, running[0].EndsAt
	}
	var pending []Request
	err = db.Where("organization_id = ? AND status = ?", orgID, Pending).Find(&pending).Error
	if len(pending) > 0 {
		r := pending[0]
		out.Request = &RequestResponse{ID: r.ID, PlanID: r.PlanID, Message: r.Message, CreatedAt: r.CreatedAt}
	}
	return out, err
}

// Ask records that an organization wants another plan.
func (s *Service) Ask(ctx context.Context, orgID uuid.UUID, in RequestInput) (Overview, error) {
	p, _ := identity.PrincipalFrom(ctx)
	var plan Plan
	var org organizations.Organization
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		if org, err = s.orgs.Lock(ctx, orgID); err != nil {
			return err
		}
		plan, err = s.plan(ctx, in.PlanID)
		if errors.Is(err, database.ErrNotFound) || (err == nil && !plan.Active) {
			return errUnknownPlan
		}
		if err != nil {
			return err
		}
		current, err := s.Current(ctx, orgID)
		if err != nil {
			return err
		}
		if current.ID == plan.ID {
			return errSamePlan
		}
		r := Request{ID: database.NewID(), OrganizationID: orgID, PlanID: plan.ID, Message: strings.TrimSpace(in.Message),
			Status: Pending, RequestedBy: &p.UserID, CreatedAt: s.now()}
		if err := database.Conn(ctx, s.db).Create(&r).Error; err != nil {
			return err
		}
		return s.record(ctx, orgID, "subscription.requested", r.ID, plan)
	})
	if database.IsUniqueViolation(err, "subscription_requests_pending_key") {
		err = errPending
	}
	if err != nil {
		return Overview{}, err
	}
	s.tellSupport(ctx, org, plan)
	return s.Overview(ctx, orgID)
}

// Withdraw cancels the pending request of an organization.
func (s *Service) Withdraw(ctx context.Context, orgID uuid.UUID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.decide(ctx, "organization_id = ?", orgID, Withdrawn); err != nil {
			return err
		}
		return s.record(ctx, orgID, "subscription.request_withdrawn", uuid.Nil, Plan{})
	})
}

// Decline answers a request without changing the plan.
func (s *Service) Decline(ctx context.Context, id uuid.UUID) error {
	var r Request
	var plan Plan
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := database.Conn(ctx, s.db).Where("id = ?", id).Take(&r).Error; err != nil {
			return notFound(err)
		}
		if err := s.decide(ctx, "id = ?", id, Declined); err != nil {
			return err
		}
		var err error
		if plan, err = s.plan(ctx, r.PlanID); err != nil {
			return err
		}
		return s.record(ctx, r.OrganizationID, "subscription.request_declined", id, plan)
	})
	if err == nil {
		s.tellAdmins(ctx, r.OrganizationID, plan, notifications.PlanDeclined)
	}
	return err
}

func (s *Service) decide(ctx context.Context, where string, id uuid.UUID, status string) error {
	p, _ := identity.PrincipalFrom(ctx)
	res := database.Conn(ctx, s.db).Model(&Request{}).Where(where, id).Where("status = ?", Pending).
		Updates(map[string]any{"status": status, "decided_by": p.UserID, "decided_at": s.now()})
	if res.Error == nil && res.RowsAffected == 0 {
		return httpx.ErrNotFound
	}
	return res.Error
}

// Activate gives an organization a plan from now on. The route is reserved for Super Admins.
// The default plan needs no subscription, so choosing it without an end just stops the running one.
func (s *Service) Activate(ctx context.Context, orgID uuid.UUID, in ActivationInput) error {
	if in.EndsAt != nil && !in.EndsAt.After(s.now()) {
		return errPast
	}
	p, _ := identity.PrincipalFrom(ctx)
	var before, plan Plan
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.orgs.Lock(ctx, orgID); err != nil {
			return notFound(err)
		}
		var err error
		if plan, err = s.plan(ctx, in.PlanID); errors.Is(err, database.ErrNotFound) {
			return errUnknownPlan
		} else if err != nil {
			return err
		}
		if before, err = s.Current(ctx, orgID); err != nil {
			return err
		}
		now, db := s.now(), database.Conn(ctx, s.db)
		// One that has expired ended on its date, not today.
		if err := db.Exec("UPDATE subscriptions SET ended_at = least(ends_at, ?) WHERE organization_id = ? AND ended_at IS NULL", now, orgID).Error; err != nil {
			return err
		}
		if !plan.IsDefault {
			row := Subscription{ID: database.NewID(), OrganizationID: orgID, PlanID: plan.ID, EndsAt: in.EndsAt,
				Note: strings.TrimSpace(in.Note), ActivatedBy: &p.UserID, CreatedAt: now}
			if err := db.Create(&row).Error; err != nil {
				return err
			}
		}
		// A request for this plan is answered by it. A request for another plan still waits.
		if err := db.Model(&Request{}).Where("organization_id = ? AND plan_id = ? AND status = ?", orgID, plan.ID, Pending).
			Updates(map[string]any{"status": Accepted, "decided_by": p.UserID, "decided_at": now}).Error; err != nil {
			return err
		}
		return s.record(ctx, orgID, "subscription.activated", orgID, plan)
	})
	if err == nil && before.ID != plan.ID {
		s.tellAdmins(ctx, orgID, plan, notifications.PlanActivated)
	}
	return err
}

// PendingRequests lists what Super Admins have to answer, oldest first.
func (s *Service) PendingRequests(ctx context.Context) ([]PendingLine, error) {
	list := []PendingLine{}
	err := database.Conn(ctx, s.db).Raw(`SELECT r.id, r.organization_id, o.name AS organization_name, r.plan_id, p.name AS plan_name,
			r.message, r.created_at, coalesce(u.full_name, '') AS requested_by, coalesce(u.email, '') AS email
		FROM subscription_requests r JOIN organizations o ON o.id = r.organization_id JOIN subscription_plans p ON p.id = r.plan_id
			LEFT JOIN users u ON u.id = r.requested_by
		WHERE r.status = ? ORDER BY r.created_at, r.id LIMIT 200`, Pending).Scan(&list).Error
	return list, err
}

func (s *Service) History(ctx context.Context, orgID uuid.UUID) ([]HistoryLine, error) {
	list := []HistoryLine{}
	err := database.Conn(ctx, s.db).Raw(`SELECT s.id, p.name AS plan_name, s.created_at AS started_at, s.ends_at, s.ended_at, s.note,
			coalesce(u.full_name, '') AS activated_by
		FROM subscriptions s JOIN subscription_plans p ON p.id = s.plan_id LEFT JOIN users u ON u.id = s.activated_by
		WHERE s.organization_id = ? ORDER BY s.created_at DESC, s.id DESC LIMIT 50`, orgID).Scan(&list).Error
	return list, err
}

// tellAdmins writes to the active admins of an organization. The change is already saved, so a failure is only logged.
func (s *Service) tellAdmins(ctx context.Context, orgID uuid.UUID, plan Plan, template notifications.Template) {
	var admins []struct{ Email, Locale, Name string }
	err := database.Conn(ctx, s.db).Raw(`SELECT u.email, u.locale, o.name FROM organization_members m
			JOIN users u ON u.id = m.user_id JOIN roles r ON r.id = m.role_id JOIN organizations o ON o.id = m.organization_id
		WHERE m.organization_id = ? AND r.key = ? AND u.status = ?`, orgID, rbac.OrganizationAdmin, users.StatusActive).Scan(&admins).Error
	for _, a := range admins {
		err = errors.Join(err, s.mail.Dispatch(ctx, notifications.Email{To: a.Email, Locale: a.Locale, Template: template,
			Path: "/organizations/" + orgID.String() + "/subscription",
			Data: map[string]string{"organization": a.Name, "plan": plan.Name.Pick(a.Locale)}}))
	}
	if err != nil {
		slog.ErrorContext(ctx, "subscription email not queued", "organization", orgID, "error", err)
	}
}

// tellSupport writes to the support address of the platform, when there is one.
func (s *Service) tellSupport(ctx context.Context, org organizations.Organization, plan Plan) {
	set, err := s.settings.Get(ctx)
	if err == nil && set.SupportEmail != "" {
		locale := i18n.Locales[0]
		err = s.mail.Dispatch(ctx, notifications.Email{To: set.SupportEmail, Locale: locale, Template: notifications.PlanRequested,
			Path: "/admin/organizations/" + org.ID.String(),
			Data: map[string]string{"organization": org.Name, "plan": plan.Name.Pick(locale)}})
	}
	if err != nil {
		slog.ErrorContext(ctx, "subscription email not queued", "organization", org.ID, "error", err)
	}
}

func (s *Service) record(ctx context.Context, orgID uuid.UUID, action string, target uuid.UUID, plan Plan) error {
	var meta map[string]any
	if plan.ID != uuid.Nil {
		meta = map[string]any{"plan_id": plan.ID, "plan": plan.Name}
	}
	return s.audit.Record(ctx, audit.Entry{OrganizationID: orgID, Action: action, TargetType: "subscription", TargetID: target, Metadata: meta})
}

func notFound(err error) error {
	if errors.Is(err, database.ErrNotFound) {
		return httpx.ErrNotFound
	}
	return err
}
