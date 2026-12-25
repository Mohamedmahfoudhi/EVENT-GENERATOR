// Package website serves the data of public event pages. It combines what other modules provide.
package website

import (
	"context"

	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
)

type Response struct {
	events.PublicResponse
}

type Handler struct{ events *events.Service }

func NewHandler(e *events.Service) *Handler { return &Handler{events: e} }

func (h *Handler) RegisterPublic(r gin.IRoutes) {
	r.GET("/public/events/:slug", httpx.Handle(h.public))
}

// Register expects a group that verified access to the event.
func (h *Handler) Register(event gin.IRoutes, g *rbac.Guard) {
	event.GET("/preview", g.Require(rbac.EventsView), httpx.Handle(h.preview))
}

func (h *Handler) build(ctx context.Context, e events.Event) (Response, error) {
	event, err := h.events.Public(ctx, e)
	return Response{PublicResponse: event}, err
}

// @Summary  Get a public event page
// @Description An old address works too: the answer then contains the current slug, to redirect to.
// @Tags     Public
// @Param    slug path string true "Slug"
// @Param    key query string false "Access key of a private event"
// @Success  200 {object} httpx.Data[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /public/events/{slug} [get]
func (h *Handler) public(c *gin.Context) error {
	e, err := h.events.FindPublic(c.Request.Context(), c.Param("slug"), c.Query("key"))
	if err != nil {
		return err
	}
	out, err := h.build(c.Request.Context(), e)
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Preview the event page before publication
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /events/{eventId}/preview [get]
func (h *Handler) preview(c *gin.Context) error {
	out, err := h.build(c.Request.Context(), events.From(c))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}
