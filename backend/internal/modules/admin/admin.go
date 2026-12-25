// Package admin exposes the Super Admin API. It only orchestrates other modules.
package admin

import (
	"context"
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"instantevent/internal/modules/audit"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/modules/users"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
)

var errOwnAccount = httpx.Conflict("own_account", "You cannot disable your own account.")

// Sessions ends the sessions of a user.
type Sessions interface {
	EndSessions(ctx context.Context, userID uuid.UUID) error
}

type OrganizationStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active suspended"`
}

type UserStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active disabled"`
}

type Service struct {
	DB       *gorm.DB
	Plans    *subscriptions.Service
	Orgs     *organizations.Service
	OrgRepo  *organizations.Repository
	Users    *users.Repository
	Sessions Sessions
	Tx       *database.TxManager
	Audit    *audit.Recorder
}

func (s *Service) setUserStatus(ctx context.Context, id uuid.UUID, status string) (users.User, error) {
	if p, _ := identity.PrincipalFrom(ctx); p.UserID == id {
		return users.User{}, errOwnAccount
	}
	var u users.User
	err := s.Tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.Users.SetStatus(ctx, id, status); err != nil {
			return err
		}
		if status == users.StatusDisabled {
			if err := s.Sessions.EndSessions(ctx, id); err != nil {
				return err
			}
		}
		if err := s.Audit.Record(ctx, audit.Entry{Action: "user.status_changed", TargetType: "user", TargetID: id,
			Metadata: map[string]any{"status": status}}); err != nil {
			return err
		}
		var err error
		u, err = s.Users.ByID(ctx, id)
		return err
	})
	return u, err
}

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// Register expects a group restricted to Super Admins.
func (h *Handler) Register(r gin.IRoutes) {
	r.GET("/organizations", httpx.Handle(h.listOrganizations))
	r.GET("/organizations/:id", httpx.Handle(h.organization))
	r.PATCH("/organizations/:id/status", httpx.Handle(h.setOrganizationStatus))
	r.GET("/users", httpx.Handle(h.listUsers))
	r.PATCH("/users/:id/status", httpx.Handle(h.setUserStatus))
}

// @Summary	List all organizations
// @Tags		Admin
// @Security	Session
// @Param		q			query		string	false	"Search"
// @Param		page		query		int	false	"Page"
// @Param		per_page	query		int	false	"Page size, 100 at most"
// @Success	200			{object}	httpx.Page[OrganizationLine]
// @Failure	404			{object}	httpx.ErrorBody
// @Router		/admin/organizations [get]
func (h *Handler) listOrganizations(c *gin.Context) error {
	p, err := httpx.BindPagination(c)
	if err != nil {
		return err
	}
	list, total, err := h.service.organizations(c.Request.Context(), httpx.Search(c), p)
	if err != nil {
		return err
	}
	return httpx.List(c, list, p, total)
}

// @Summary	Suspend or reactivate an organization
// @Tags		Admin
// @Security	Session
// @Param		id		path		string						true	"Organization ID"
// @Param		body	body		OrganizationStatusRequest	true	"Status"
// @Success	200		{object}	httpx.Data[organizations.Response]
// @Failure	404		{object}	httpx.ErrorBody
// @Router		/admin/organizations/{id}/status [patch]
func (h *Handler) setOrganizationStatus(c *gin.Context) error {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		return err
	}
	var in OrganizationStatusRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	org, err := h.service.Orgs.SetStatus(c.Request.Context(), id, in.Status)
	if err != nil {
		return notFound(err)
	}
	return httpx.OK(c, organizations.NewResponse(org))
}

// @Summary	List all users
// @Tags		Admin
// @Security	Session
// @Param		q			query		string	false	"Search"
// @Param		page		query		int	false	"Page"
// @Param		per_page	query		int	false	"Page size, 100 at most"
// @Success	200			{object}	httpx.Page[users.Response]
// @Failure	404			{object}	httpx.ErrorBody
// @Router		/admin/users [get]
func (h *Handler) listUsers(c *gin.Context) error {
	p, err := httpx.BindPagination(c)
	if err != nil {
		return err
	}
	list, total, err := h.service.Users.List(c.Request.Context(), httpx.Search(c), p.Page, p.PerPage)
	if err != nil {
		return err
	}
	return httpx.List(c, mapAll(list, users.NewResponse), p, total)
}

// @Summary		Disable or enable a user
// @Description	Disabling signs the user out everywhere.
// @Tags			Admin
// @Security		Session
// @Param			id		path		string				true	"User ID"
// @Param			body	body		UserStatusRequest	true	"Status"
// @Success		200		{object}	httpx.Data[users.Response]
// @Failure		404		{object}	httpx.ErrorBody
// @Failure		409		{object}	httpx.ErrorBody
// @Router			/admin/users/{id}/status [patch]
func (h *Handler) setUserStatus(c *gin.Context) error {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		return err
	}
	var in UserStatusRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	u, err := h.service.setUserStatus(c.Request.Context(), id, in.Status)
	if err != nil {
		return notFound(err)
	}
	return httpx.OK(c, users.NewResponse(u))
}

func notFound(err error) error {
	if errors.Is(err, database.ErrNotFound) {
		return httpx.ErrNotFound
	}
	return err
}

func mapAll[A, B any](in []A, fn func(A) B) []B {
	out := make([]B, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}
