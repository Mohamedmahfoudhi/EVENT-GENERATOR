package events

import (
	"errors"

	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
	"instantevent/internal/platform/images"
)

// ImagesRoute is excluded from the global body limit because it applies its own.
const ImagesRoute = "/api/v1/events/:eventId/images"

const (
	maxImageBytes = 5 << 20
	eventKey      = "events.event"
)

type Handler struct {
	service *Service
	guard   *rbac.Guard
}

func NewHandler(s *Service, g *rbac.Guard) *Handler { return &Handler{service: s, guard: g} }

// Access verifies that the user may work on the :eventId of the URL, and loads the event.
// Events of other organizations and unassigned events do not exist for the user.
func (h *Handler) Access() gin.HandlerFunc {
	return func(c *gin.Context) {
		e, a, err := h.access(c)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		rbac.SetAccess(c, a)
		c.Set(eventKey, e)
		c.Next()
	}
}

func (h *Handler) access(c *gin.Context) (Event, rbac.Access, error) {
	ctx := c.Request.Context()
	p, _ := identity.PrincipalFrom(ctx)
	id, err := httpx.PathID(c, "eventId")
	if err != nil {
		return Event{}, rbac.Access{}, err
	}
	e, err := h.service.repo.ByID(ctx, id)
	if errors.Is(err, database.ErrNotFound) {
		return e, rbac.Access{}, httpx.ErrNotFound
	}
	if err != nil {
		return e, rbac.Access{}, err
	}
	a, err := h.guard.Resolve(ctx, e.OrganizationID, p.UserID, c.Request.Method)
	if err != nil || a.Can(rbac.EventsAll) {
		return e, a, err
	}
	assigned, err := h.service.repo.IsAssigned(ctx, e.ID, a.MemberID)
	if err == nil && !assigned {
		err = httpx.ErrNotFound
	}
	return e, a, err
}

// From returns the event loaded by Access.
func From(c *gin.Context) Event {
	v, _ := c.Get(eventKey)
	e, _ := v.(Event)
	return e
}

func (h *Handler) RegisterPublic(r gin.IRoutes) {
	r.GET("/public/events", httpx.Handle(h.publicList))
}

// Register takes a group that verified the membership, and a group that verified the event.
func (h *Handler) Register(org, event gin.IRoutes) {
	g := h.guard
	org.GET("/events", g.Require(rbac.EventsView), httpx.Handle(h.list))
	org.POST("/events", g.Require(rbac.EventsCreate), httpx.Handle(h.create))
	event.GET("", g.Require(rbac.EventsView), httpx.Handle(h.get))
	event.PUT("", g.Require(rbac.EventsUpdate), httpx.Handle(h.update))
	event.DELETE("", g.Require(rbac.EventsDelete), httpx.Handle(h.delete))
	event.PATCH("/status", g.Require(rbac.EventsPublish), httpx.Handle(h.setStatus))
	event.GET("/public-url", g.Require(rbac.EventsView), httpx.Handle(h.publicURL))
	event.GET("/slug-check", g.Require(rbac.EventsSlug), httpx.Handle(h.checkSlug))
	event.PATCH("/slug", g.Require(rbac.EventsSlug), httpx.Handle(h.setSlug))
	event.GET("/program", g.Require(rbac.EventsView), httpx.Handle(h.program))
	event.PUT("/program", g.Require(rbac.EventsUpdate), httpx.Handle(h.setProgram))
	event.POST("/images", g.Require(rbac.EventsUpdate), httpx.Handle(h.addImage))
	event.GET("/assignments", g.Require(rbac.EventsView), httpx.Handle(h.assignees))
	event.PUT("/assignments", g.Require(rbac.EventsAssign), httpx.Handle(h.setAssignees))
}

// @Summary  Browse upcoming public events
// @Tags     Public
// @Param    q query string false "Search in titles and cities"
// @Param    category query string false "Category"
// @Param    page query int false "Page"
// @Param    per_page query int false "Page size, 100 at most"
// @Success  200 {object} httpx.Page[PublicSummary]
// @Router   /public/events [get]
func (h *Handler) publicList(c *gin.Context) error {
	p, err := httpx.BindPagination(c)
	if err != nil {
		return err
	}
	list, total, err := h.service.PublicList(c.Request.Context(), httpx.Search(c), c.Query("category"), p)
	if err != nil {
		return err
	}
	return httpx.List(c, list, p, total)
}

// @Summary  List events
// @Description Members without access to every event only see the ones assigned to them.
// @Tags     Events
// @Security Session
// @Param    orgId path string true "Organization ID"
// @Param    status query string false "Status"
// @Param    q query string false "Search in titles"
// @Param    page query int false "Page"
// @Param    per_page query int false "Page size, 100 at most"
// @Success  200 {object} httpx.Page[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /organizations/{orgId}/events [get]
func (h *Handler) list(c *gin.Context) error {
	p, err := httpx.BindPagination(c)
	if err != nil {
		return err
	}
	list, total, err := h.service.List(c.Request.Context(), rbac.AccessFrom(c),
		Filter{Status: c.Query("status"), Search: httpx.Search(c), Page: p.Page, PerPage: p.PerPage})
	if err != nil {
		return err
	}
	return httpx.List(c, list, p, total)
}

// @Summary  Create a draft event
// @Description The public address is generated from the title.
// @Tags     Events
// @Security Session
// @Param    orgId path string true "Organization ID"
// @Param    body body CreateRequest true "Event"
// @Success  201 {object} httpx.Data[Response]
// @Failure  403 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /organizations/{orgId}/events [post]
func (h *Handler) create(c *gin.Context) error {
	var in CreateRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	e, err := h.service.Create(c.Request.Context(), rbac.AccessFrom(c), in)
	if err != nil {
		return err
	}
	return httpx.Created(c, h.service.response(e))
}

// @Summary  Get an event
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /events/{eventId} [get]
func (h *Handler) get(c *gin.Context) error { return httpx.OK(c, h.service.response(From(c))) }

// @Summary  Replace the event details
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body UpdateRequest true "Event"
// @Success  200 {object} httpx.Data[Response]
// @Failure  403 {object} httpx.ErrorBody
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /events/{eventId} [put]
func (h *Handler) update(c *gin.Context) error {
	var in UpdateRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	e, err := h.service.Update(c.Request.Context(), From(c).ID, in)
	if err != nil {
		return err
	}
	return httpx.OK(c, h.service.response(e))
}

// @Summary  Delete a draft
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  204
// @Failure  403 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Router   /events/{eventId} [delete]
func (h *Handler) delete(c *gin.Context) error {
	if err := h.service.Delete(c.Request.Context(), From(c).ID); err != nil {
		return err
	}
	return httpx.NoContent(c)
}

// @Summary  Publish, close, reopen, complete or cancel an event
// @Description Publishing answers event_not_ready with the missing fields when the event is incomplete.
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body StatusRequest true "Status"
// @Success  200 {object} httpx.Data[Response]
// @Failure  403 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Router   /events/{eventId}/status [patch]
func (h *Handler) setStatus(c *gin.Context) error {
	var in StatusRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	e, err := h.service.SetStatus(c.Request.Context(), From(c).ID, in.Status)
	if err != nil {
		return err
	}
	return httpx.OK(c, h.service.response(e))
}

// @Summary  Get the public address of an event
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[PublicURLResponse]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /events/{eventId}/public-url [get]
func (h *Handler) publicURL(c *gin.Context) error {
	e := From(c)
	return httpx.OK(c, PublicURLResponse{URL: h.service.PublicURL(e), Slug: e.Slug, Reachable: e.PublishedAt != nil})
}

// @Summary  Check whether an address is available
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    slug query string true "Slug"
// @Success  200 {object} httpx.Data[SlugCheckResponse]
// @Failure  403 {object} httpx.ErrorBody
// @Router   /events/{eventId}/slug-check [get]
func (h *Handler) checkSlug(c *gin.Context) error {
	out, err := h.service.CheckSlug(c.Request.Context(), From(c), c.Query("slug"))
	if err != nil {
		return err
	}
	return httpx.OK(c, out)
}

// @Summary  Change the public address
// @Description The previous address redirects to the new one.
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body SlugRequest true "Slug"
// @Success  200 {object} httpx.Data[Response]
// @Failure  403 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /events/{eventId}/slug [patch]
func (h *Handler) setSlug(c *gin.Context) error {
	var in SlugRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	e, err := h.service.SetSlug(c.Request.Context(), From(c).ID, in.Slug)
	if err != nil {
		return err
	}
	return httpx.OK(c, h.service.response(e))
}

// @Summary  Get the speakers, agenda and sponsors
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[ProgramResponse]
// @Router   /events/{eventId}/program [get]
func (h *Handler) program(c *gin.Context) error {
	p, err := h.service.Program(c.Request.Context(), From(c).ID)
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

// @Summary  Replace the speakers, agenda and sponsors
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body ProgramRequest true "Program"
// @Success  200 {object} httpx.Data[ProgramResponse]
// @Failure  400 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /events/{eventId}/program [put]
func (h *Handler) setProgram(c *gin.Context) error {
	var in ProgramRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	p, err := h.service.SetProgram(c.Request.Context(), From(c).ID, in)
	if err != nil {
		return err
	}
	return httpx.OK(c, p)
}

// @Summary  Upload an image for the event
// @Description PNG, JPEG or WebP, 5 MB at most. Images that stay unused are deleted after a day.
// @Tags     Events
// @Security Session
// @Accept   multipart/form-data
// @Param    eventId path string true "Event ID"
// @Param    file formData file true "Image"
// @Success  201 {object} httpx.Data[ImageResponse]
// @Failure  413 {object} httpx.ErrorBody
// @Failure  415 {object} httpx.ErrorBody
// @Router   /events/{eventId}/images [post]
func (h *Handler) addImage(c *gin.Context) error {
	data, err := images.ReadUpload(c, maxImageBytes)
	if err != nil {
		return err
	}
	img, err := h.service.AddImage(c.Request.Context(), From(c), data)
	if err != nil {
		return err
	}
	return httpx.Created(c, img)
}

// @Summary  List who works on the event
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Success  200 {object} httpx.Data[[]AssigneeResponse]
// @Router   /events/{eventId}/assignments [get]
func (h *Handler) assignees(c *gin.Context) error {
	list, err := h.service.Assignees(c.Request.Context(), From(c).ID)
	if err != nil {
		return err
	}
	return httpx.OK(c, list)
}

// @Summary  Choose who works on the event
// @Tags     Events
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    body body AssignmentsRequest true "Members"
// @Success  200 {object} httpx.Data[[]AssigneeResponse]
// @Failure  400 {object} httpx.ErrorBody
// @Failure  403 {object} httpx.ErrorBody
// @Router   /events/{eventId}/assignments [put]
func (h *Handler) setAssignees(c *gin.Context) error {
	var in AssignmentsRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	list, err := h.service.SetAssignees(c.Request.Context(), From(c), in.MemberIDs)
	if err != nil {
		return err
	}
	return httpx.OK(c, list)
}
