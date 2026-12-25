package rbac

import (
	"github.com/gin-gonic/gin"

	"instantevent/internal/platform/httpx"
)

type Handler struct{ repo *Repository }

func NewHandler(r *Repository) *Handler { return &Handler{repo: r} }

// Register expects a group that already requires a session.
func (h *Handler) Register(r gin.IRoutes) {
	r.GET("/roles", httpx.Handle(h.list))
}

// @Summary	List roles and their permissions
// @Tags		Roles
// @Security	Session
// @Success	200	{object}	httpx.Data[[]RoleResponse]
// @Failure	401	{object}	httpx.ErrorBody
// @Router		/roles [get]
func (h *Handler) list(c *gin.Context) error {
	roles, err := h.repo.List(c.Request.Context())
	if err != nil {
		return err
	}
	return httpx.OK(c, roles)
}
