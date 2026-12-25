package reports

import (
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/platform/httpx"
)

type Handler struct {
	service *Service
	plans   *subscriptions.Service
}

func NewHandler(s *Service, p *subscriptions.Service) *Handler { return &Handler{service: s, plans: p} }

// Register takes a group with a verified membership, one with verified access to an event, and one for Super Admins.
func (h *Handler) Register(org, event, admin gin.IRoutes, g *rbac.Guard) {
	org.GET("/statistics", g.Require(rbac.ReportsView), httpx.Handle(h.organization))
	event.GET("/statistics", g.Require(rbac.ReportsView), httpx.Handle(h.event))
	admin.GET("/statistics", httpx.Handle(h.platform))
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
	if err := h.plans.RequireAnalytics(c.Request.Context(), rbac.AccessFrom(c).OrganizationID); err != nil {
		return err
	}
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
	if err := h.plans.RequireAnalytics(c.Request.Context(), rbac.AccessFrom(c).OrganizationID); err != nil {
		return err
	}
	out, err := h.service.Event(c.Request.Context(), events.From(c), period(c))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Statistics of the platform
// @Tags     Admin
// @Security Session
// @Param    days query int false "7, 30 or 90 days of registrations"
// @Success  200 {object} httpx.Data[PlatformStats]
// @Router   /admin/statistics [get]
func (h *Handler) platform(c *gin.Context) error {
	out, err := h.service.Platform(c.Request.Context(), period(c))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}
