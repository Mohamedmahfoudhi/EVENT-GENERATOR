package bookings

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

func (h *Handler) RegisterPublic(r gin.IRoutes) {
	r.POST("/public/events/:slug/bookings", httpx.Handle(h.create))
	r.GET("/public/bookings/:reference", httpx.Handle(h.show))
	r.POST("/public/bookings/:reference/cancel", httpx.Handle(h.cancelOwn))
}

// Register expects a group that verified access to the event.
func (h *Handler) Register(event gin.IRoutes, g *rbac.Guard) {
	event.GET("/bookings", g.Require(rbac.BookingsView), httpx.Handle(h.list))
	event.GET("/bookings/export", g.Require(rbac.BookingsView), httpx.Handle(h.export))
	event.POST("/bookings/:bookingId/cancel", g.Require(rbac.BookingsManage), httpx.Handle(h.cancel))
	event.POST("/bookings/:bookingId/resend", g.Require(rbac.BookingsManage), httpx.Handle(h.resend))
}

// @Summary  Book tickets
// @Description Send the same Idempotency-Key when a request is repeated: the first booking is returned and nothing is booked twice.
// @Tags     Public
// @Param    slug path string true "Slug of the event"
// @Param    Idempotency-Key header string true "Random text of 16 to 64 characters"
// @Param    body body CreateRequest true "Booking"
// @Success  201 {object} httpx.Data[CreatedResponse]
// @Failure  400 {object} httpx.ErrorBody
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody "sold_out, event_full, sales_closed, registrations_closed, idempotency_conflict"
// @Failure  422 {object} httpx.ErrorBody
// @Failure  429 {object} httpx.ErrorBody
// @Router   /public/events/{slug}/bookings [post]
func (h *Handler) create(c *gin.Context) error {
	var in CreateRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	b, err := h.service.Create(c.Request.Context(), c.Param("slug"), c.GetHeader("Idempotency-Key"), in)
	if err != nil {
		return err
	}
	return httpx.Created(c, h.service.created(b))
}

// @Summary  Open a booking with its link
// @Tags     Public
// @Param    reference path string true "Reference"
// @Param    Booking-Token header string true "Token of the link"
// @Success  200 {object} httpx.Data[ParticipantResponse]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /public/bookings/{reference} [get]
func (h *Handler) show(c *gin.Context) error {
	b, err := h.find(c)
	if err != nil {
		return err
	}
	return h.answer(c, b)
}

// @Summary  Cancel one's own booking
// @Tags     Public
// @Param    reference path string true "Reference"
// @Param    Booking-Token header string true "Token of the link"
// @Success  200 {object} httpx.Data[ParticipantResponse]
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Router   /public/bookings/{reference}/cancel [post]
func (h *Handler) cancelOwn(c *gin.Context) error {
	b, err := h.find(c)
	if err != nil {
		return err
	}
	if b, err = h.service.Cancel(c.Request.Context(), b.EventID, b.ID, ByParticipant); err != nil {
		return err
	}
	return h.answer(c, b)
}

func (h *Handler) find(c *gin.Context) (Booking, error) {
	return h.service.Find(c.Request.Context(), c.Param("reference"), c.GetHeader("Booking-Token"))
}

func (h *Handler) answer(c *gin.Context, b Booking) error {
	out, err := h.service.forParticipant(c.Request.Context(), b)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	return httpx.OK(c, out)
}

// @Summary  List the registrations of an event
// @Tags     Bookings
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    status query string false "confirmed or cancelled"
// @Param    ticket_type query string false "Ticket type ID"
// @Param    attendance query string false "in or out"
// @Param    q query string false "Search in names, emails and references"
// @Param    page query int false "Page"
// @Param    per_page query int false "Page size, 100 at most"
// @Success  200 {object} httpx.Page[Response]
// @Failure  403 {object} httpx.ErrorBody
// @Router   /events/{eventId}/bookings [get]
func (h *Handler) list(c *gin.Context) error {
	p, err := httpx.BindPagination(c)
	if err != nil {
		return err
	}
	f := filter(c)
	f.Page, f.PerPage = p.Page, p.PerPage
	list, total, err := h.service.Repo.list(c.Request.Context(), f)
	if err != nil {
		return err
	}
	out := make([]Response, len(list))
	for i, b := range list {
		out[i] = newResponse(b)
	}
	return httpx.List(c, out, p, total)
}

func filter(c *gin.Context) Filter {
	f := Filter{EventID: events.From(c).ID, Status: c.Query("status"), Attendance: c.Query("attendance"), Search: httpx.Search(c)}
	if id, err := uuid.Parse(c.Query("ticket_type")); err == nil {
		f.TicketTypeID = &id
	}
	return f
}

// @Summary  Download the participants as an Excel file
// @Description One row per ticket, with the same filters as the list.
// @Tags     Bookings
// @Security Session
// @Produce  application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param    eventId path string true "Event ID"
// @Param    locale query string false "en, fr or ar"
// @Param    status query string false "confirmed or cancelled"
// @Param    ticket_type query string false "Ticket type ID"
// @Param    attendance query string false "in or out"
// @Param    q query string false "Search in names, emails and references"
// @Success  200 {file} file
// @Failure  403 {object} httpx.ErrorBody
// @Router   /events/{eventId}/bookings/export [get]
func (h *Handler) export(c *gin.Context) error {
	e, locale := events.From(c), c.Query("locale")
	if !i18n.Supported(locale) {
		locale = e.DefaultLocale
	}
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", `attachment; filename="`+e.Slug+`.xlsx"`)
	c.Header("Cache-Control", "no-store")
	if err := h.service.Export(c.Request.Context(), c.Writer, e, filter(c), locale); err != nil {
		if !c.Writer.Written() {
			c.Writer.Header().Del("Content-Type")
			c.Writer.Header().Del("Content-Disposition")
			return err
		}
		// Part of the file has left. It is an unfinished archive, which Excel refuses to open.
		slog.ErrorContext(c.Request.Context(), "export interrupted", "event_id", e.ID, "error", err)
	}
	return nil
}

// @Summary  Cancel a registration
// @Description The participant receives an email and the places are free again.
// @Tags     Bookings
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    bookingId path string true "Booking ID"
// @Success  200 {object} httpx.Data[Response]
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Router   /events/{eventId}/bookings/{bookingId}/cancel [post]
func (h *Handler) cancel(c *gin.Context) error {
	id, err := httpx.PathID(c, "bookingId")
	if err != nil {
		return err
	}
	b, err := h.service.Cancel(c.Request.Context(), events.From(c).ID, id, ByOrganizer)
	if err != nil {
		return err
	}
	return httpx.OK(c, newResponse(b))
}

// @Summary  Send the confirmation email again
// @Tags     Bookings
// @Security Session
// @Param    eventId path string true "Event ID"
// @Param    bookingId path string true "Booking ID"
// @Success  204
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Router   /events/{eventId}/bookings/{bookingId}/resend [post]
func (h *Handler) resend(c *gin.Context) error {
	id, err := httpx.PathID(c, "bookingId")
	if err != nil {
		return err
	}
	if err := h.service.Resend(c.Request.Context(), events.From(c).ID, id); err != nil {
		return err
	}
	return httpx.NoContent(c)
}
