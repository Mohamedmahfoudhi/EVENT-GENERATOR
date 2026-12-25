package users

import (
	"github.com/gin-gonic/gin"

	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// Register expects a group that already requires a session.
func (h *Handler) Register(r gin.IRoutes) {
	r.PUT("/users/me", httpx.Handle(h.updateProfile))
}

// @Summary	Update my profile
// @Tags		Users
// @Security	Session
// @Param		body	body		UpdateProfileRequest	true	"Profile"
// @Success	200		{object}	httpx.Data[Response]
// @Failure	401		{object}	httpx.ErrorBody
// @Failure	422		{object}	httpx.ErrorBody
// @Router		/users/me [put]
func (h *Handler) updateProfile(c *gin.Context) error {
	p, _ := identity.PrincipalFrom(c.Request.Context())
	var in UpdateProfileRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	u, err := h.service.UpdateProfile(c.Request.Context(), p.UserID, in)
	if err != nil {
		return err
	}
	return httpx.OK(c, NewResponse(u))
}
