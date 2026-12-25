package admin

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
)

type OrganizationLine struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	PlanName  i18n.Text `json:"plan_name"`
	// PlanEndsAt is empty when the plan has no end.
	PlanEndsAt *time.Time `json:"plan_ends_at"`
	Members    int        `json:"members"`
	Events     int        `json:"events"`
}

type Contact struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
}

type OrganizationDetail struct {
	organizations.Response
	Admins       []Contact                   `json:"admins"`
	Subscription subscriptions.Overview      `json:"subscription"`
	History      []subscriptions.HistoryLine `json:"history"`
}

func (s *Service) organizations(ctx context.Context, search string, p httpx.Pagination) ([]OrganizationLine, int64, error) {
	db, like := database.Conn(ctx, s.DB), database.Contains(search)
	var total int64
	if err := db.Raw("SELECT count(*) FROM organizations WHERE name ILIKE ?", like).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	list := []OrganizationLine{}
	err := db.Raw(`SELECT o.id, o.name, o.type, o.status, o.created_at, p.name AS plan_name, s.ends_at AS plan_ends_at,
			(SELECT count(*) FROM organization_members m WHERE m.organization_id = o.id) AS members,
			(SELECT count(*) FROM events e WHERE e.organization_id = o.id) AS events
		FROM organizations o
			LEFT JOIN subscriptions s ON s.organization_id = o.id AND s.ended_at IS NULL AND (s.ends_at IS NULL OR s.ends_at > now())
			JOIN subscription_plans p ON p.id = coalesce(s.plan_id, (SELECT id FROM subscription_plans WHERE is_default))
		WHERE o.name ILIKE ? ORDER BY o.created_at DESC, o.id DESC LIMIT ? OFFSET ?`, like, p.PerPage, (p.Page-1)*p.PerPage).Scan(&list).Error
	return list, total, err
}

func (s *Service) organization(ctx context.Context, id uuid.UUID) (OrganizationDetail, error) {
	var out OrganizationDetail
	org, err := s.OrgRepo.ByID(ctx, id)
	if err != nil {
		return out, notFound(err)
	}
	out.Response, out.Admins = organizations.NewResponse(org), []Contact{}
	if err := database.Conn(ctx, s.DB).Raw(`SELECT u.full_name, u.email FROM organization_members m
			JOIN users u ON u.id = m.user_id JOIN roles r ON r.id = m.role_id
		WHERE m.organization_id = ? AND r.key = ? ORDER BY m.created_at`, id, rbac.OrganizationAdmin).Scan(&out.Admins).Error; err != nil {
		return out, err
	}
	if out.Subscription, err = s.Plans.Overview(ctx, id); err != nil {
		return out, err
	}
	out.History, err = s.Plans.History(ctx, id)
	return out, err
}

// @Summary		Get an organization with its admins, plan and usage
// @Description	Super Admins see the account of an organization, not its events or participants.
// @Tags			Admin
// @Security		Session
// @Param			id	path		string	true	"Organization ID"
// @Success		200	{object}	httpx.Data[OrganizationDetail]
// @Failure		404	{object}	httpx.ErrorBody
// @Router			/admin/organizations/{id} [get]
func (h *Handler) organization(c *gin.Context) error {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		return err
	}
	out, err := h.service.organization(c.Request.Context(), id)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}
