package tickets

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

// Register expects a group that verified access to the event.
func (h *Handler) Register(event gin.IRoutes, g *rbac.Guard) {
	event.GET("/ticket-types", g.Require(rbac.EventsView), httpx.Handle(h.list))
	event.POST("/ticket-types", g.Require(rbac.TicketsManage), httpx.Handle(h.create))
	event.PUT("/ticket-types/:typeId", g.Require(rbac.TicketsManage), httpx.Handle(h.update))
	event.DELETE("/ticket-types/:typeId", g.Require(rbac.TicketsManage), httpx.Handle(h.delete))
}

// @Summary  List the ticket types of an event
// @Tags     Tickets
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[[]Response]
// @Router   /events/{eventId}/ticket-types [get]
func (h *Handler) list(c *gin.Context) error {
	e := events.From(c)
	list, err := h.service.ForEvent(c.Request.Context(), e.ID)
	if err != nil {
		return err
	}
	out := make([]Response, len(list))
	for i, t := range list {
		out[i] = h.service.response(e, t)
	}
	return httpx.OK(c, out)
}

// @Summary  Create a ticket type
// @Description Tickets are free in this version. An invitation type gets a secret link.
// @Tags     Tickets
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body Input true "Ticket type"
// @Success  201 {object} httpx.Data[Response]
// @Failure  403 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /events/{eventId}/ticket-types [post]
func (h *Handler) create(c *gin.Context) error {
	out, err := h.save(c, nil)
	if err != nil {
		return err
	}
	return httpx.Created(c, out)
}

// @Summary  Replace a ticket type
// @Tags     Tickets
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    typeId path string true "Ticket type ID"
// @Param    body body Input true "Ticket type"
// @Success  200 {object} httpx.Data[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /events/{eventId}/ticket-types/{typeId} [put]
func (h *Handler) update(c *gin.Context) error {
	id, err := httpx.PathID(c, "typeId")
	if err != nil {
		return err
	}
	out, err := h.save(c, &id)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

func (h *Handler) save(c *gin.Context, id *uuid.UUID) (Response, error) {
	var in Input
	if err := httpx.BindJSON(c, &in); err != nil {
		return Response{}, err
	}
	return h.service.Save(c.Request.Context(), events.From(c).ID, id, in)
}

// @Summary  Delete a ticket type that was never booked
// @Tags     Tickets
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    typeId path string true "Ticket type ID"
// @Success  204
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Router   /events/{eventId}/ticket-types/{typeId} [delete]
func (h *Handler) delete(c *gin.Context) error {
	id, err := httpx.PathID(c, "typeId")
	if err != nil {
		return err
	}
	if err := h.service.Delete(c.Request.Context(), events.From(c).ID, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
