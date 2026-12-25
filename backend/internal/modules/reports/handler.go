package reports

import (
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// Register takes a group with a verified membership, and one with verified access to an event.
func (h *Handler) Register(org, event gin.IRoutes, g *rbac.Guard) {
	org.GET("/statistics", g.Require(rbac.ReportsView), httpx.Handle(h.organization))
	event.GET("/statistics", g.Require(rbac.ReportsView), httpx.Handle(h.event))
}

// period reads ?days=. Only the offered periods are accepted.
func period(c *gin.Context) int {
	if n, err := strconv.Atoi(c.Query("days")); err == nil && slices.Contains([]int{7, 30, 90}, n) {
		return n
	}
	return 30
}

// @Summary  Statistics of the events of an organization
// @Description Members who only see their assigned events get the statistics of those.
// @Tags     Statistics
// @Security Session
// @Param    orgId path string true "Organization ID"
// @Param    days query int false "7, 30 or 90 days of registrations"
// @Success  200 {object} httpx.Data[OrganizationStats]
// @Failure  403 {object} httpx.ErrorBody
// @Router   /organizations/{orgId}/statistics [get]
func (h *Handler) organization(c *gin.Context) error {
	out, err := h.service.Organization(c.Request.Context(), rbac.AccessFrom(c), period(c))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Statistics of an event
// @Tags     Statistics
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    days query int false "7, 30 or 90 days of registrations"
// @Success  200 {object} httpx.Data[EventStats]
// @Failure  403 {object} httpx.ErrorBody
// @Router   /events/{eventId}/statistics [get]
func (h *Handler) event(c *gin.Context) error {
	out, err := h.service.Event(c.Request.Context(), events.From(c), period(c))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}
