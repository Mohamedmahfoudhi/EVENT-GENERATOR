package checkin

import (
	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// Register expects a group that verified access to the event.
func (h *Handler) Register(event gin.IRoutes, g *rbac.Guard) {
	event.GET("/check-ins", g.Require(rbac.CheckinScan), httpx.Handle(h.progress))
	event.POST("/check-ins", g.Require(rbac.CheckinScan), httpx.Handle(h.scan))
	event.GET("/check-ins/search", g.Require(rbac.CheckinScan), httpx.Handle(h.search))
	event.DELETE("/check-ins/:ticketId", g.Require(rbac.CheckinUndo), httpx.Handle(h.undo))
}

// @Summary  Count expected and admitted participants
// @Tags     Check-in
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[Progress]
// @Router   /events/{eventId}/check-ins [get]
func (h *Handler) progress(c *gin.Context) error {
	out, err := h.service.Progress(c.Request.Context(), events.From(c).ID)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Check a ticket in
// @Description Answers 200 for every scan. The result tells whether the person may enter: accepted, already, cancelled, wrong_event or unknown.
// @Tags     Check-in
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body Request true "QR code or ticket ID"
// @Success  200 {object} httpx.Data[ScanResponse]
// @Failure  409 {object} httpx.ErrorBody
// @Router   /events/{eventId}/check-ins [post]
func (h *Handler) scan(c *gin.Context) error {
	var in Request
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	out, err := h.service.Scan(c.Request.Context(), events.From(c), in)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Find valid tickets by name, email or reference
// @Tags     Check-in
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    q query string true "Text to find"
// @Success  200 {object} httpx.Data[[]Ticket]
// @Router   /events/{eventId}/check-ins/search [get]
func (h *Handler) search(c *gin.Context) error {
	out, err := h.service.Search(c.Request.Context(), events.From(c).ID, httpx.Search(c))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Undo a check-in
// @Tags     Check-in
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    ticketId path string true "Ticket ID"
// @Success  204
// @Failure  403 {object} httpx.ErrorBody
// @Failure  404 {object} httpx.ErrorBody
// @Router   /events/{eventId}/check-ins/{ticketId} [delete]
func (h *Handler) undo(c *gin.Context) error {
	id, err := httpx.PathID(c, "ticketId")
	if err != nil {
		return err
	}
	if err := h.service.Undo(c.Request.Context(), events.From(c), id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
