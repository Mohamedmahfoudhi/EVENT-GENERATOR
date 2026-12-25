// Package website serves event pages: their data and their design. It combines what other modules provide.
package website

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/subscriptions"
	"instantevent/internal/modules/templates"
	"instantevent/internal/modules/tickets"
	"instantevent/internal/platform/httpx"
)

type Response struct {
	events.PublicResponse
	Page templates.Config `json:"page"`
	// Images used by the design, by ID.
	Images  map[uuid.UUID]events.ImageResponse `json:"images"`
	Tickets []tickets.Public                   `json:"tickets"`
	// Credit tells whether the page mentions Instant Event. Some plans remove it.
	Credit bool `json:"credit"`
}

type PageRequest struct {
	TemplateID *uuid.UUID       `json:"template_id"`
	Config     templates.Config `json:"config"`
}

type Handler struct {
	events    *events.Service
	templates *templates.Service
	tickets   *tickets.Service
	plans     *subscriptions.Service
}

func NewHandler(e *events.Service, t *templates.Service, k *tickets.Service, p *subscriptions.Service) *Handler {
	return &Handler{events: e, templates: t, tickets: k, plans: p}
}

func (h *Handler) RegisterPublic(r gin.IRoutes) {
	r.GET("/public/events/:slug", httpx.Handle(h.public))
}

// Register expects a group that verified access to the event.
func (h *Handler) Register(event gin.IRoutes, g *rbac.Guard) {
	event.GET("/preview", g.Require(rbac.EventsView), httpx.Handle(h.preview))
	event.GET("/page", g.Require(rbac.EventsView), httpx.Handle(h.page))
	event.PUT("/page", g.Require(rbac.EventsUpdate), httpx.Handle(h.setPage))
}

func (h *Handler) build(ctx context.Context, e events.Event, invite string) (Response, error) {
	event, err := h.events.Public(ctx, e)
	if err != nil {
		return Response{}, err
	}
	page, err := h.templates.Page(ctx, e.ID)
	if err != nil {
		return Response{}, err
	}
	images, err := h.events.Images(ctx, e.ID, page.Config.ImageIDs())
	if err != nil {
		return Response{}, err
	}
	plan, err := h.plans.Current(ctx, e.OrganizationID)
	if err != nil {
		return Response{}, err
	}
	types, err := h.tickets.Public(ctx, e, invite)
	return Response{PublicResponse: event, Page: page.Config, Images: images, Tickets: types, Credit: !plan.CustomBranding}, err
}

// @Summary  Get a public event page
// @Description An old address works too: the answer then contains the current slug, to redirect to.
// @Tags     Public
// @Param    slug path string true "Slug"
// @Param    key query string false "Access key of a private event"
// @Param    invite query string false "Code that shows an invitation ticket"
// @Success  200 {object} httpx.Data[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /public/events/{slug} [get]
func (h *Handler) public(c *gin.Context) error {
	e, err := h.events.FindPublic(c.Request.Context(), c.Param("slug"), c.Query("key"))
	if err != nil {
		return err
	}
	return h.answer(c, e)
}

// @Summary  Preview the event page before publication
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /events/{eventId}/preview [get]
func (h *Handler) preview(c *gin.Context) error { return h.answer(c, events.From(c)) }

func (h *Handler) answer(c *gin.Context, e events.Event) error {
	out, err := h.build(c.Request.Context(), e, c.Query("invite"))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Get the design of the event page
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[templates.Page]
// @Router   /events/{eventId}/page [get]
func (h *Handler) page(c *gin.Context) error {
	p, err := h.templates.Page(c.Request.Context(), events.From(c).ID)
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

// @Summary  Replace the design of the event page
// @Description The configuration only accepts known sections, variants, fonts and readable colors.
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body PageRequest true "Design"
// @Success  200 {object} httpx.Data[templates.Page]
// @Failure  400 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /events/{eventId}/page [put]
func (h *Handler) setPage(c *gin.Context) error {
	var in PageRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	if err := in.Config.Check(); err != nil {
		return err
	}
	ctx, id := c.Request.Context(), events.From(c).ID
	if in.TemplateID != nil {
		if known, err := h.templates.Exists(ctx, *in.TemplateID); err != nil {
			return err
		} else if !known {
			in.TemplateID = nil // the template was removed since the page was loaded
		}
	}
	_, err := h.events.Change(ctx, id, "event.page_updated", func(ctx context.Context, _ events.Event) error {
		if err := h.events.CheckImages(ctx, id, in.Config.ImageIDs()...); err != nil {
			return err
		}
		return h.templates.SavePage(ctx, templates.Page{EventID: id, TemplateID: in.TemplateID, Config: in.Config})
	})
	if err != nil {
		return err
	}
	return h.page(c)
}
