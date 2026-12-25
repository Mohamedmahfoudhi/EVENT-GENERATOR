package templates

import (
	"errors"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
)

type Handler struct{ service *Service }

func NewHandler(s *Service) *Handler { return &Handler{service: s} }

func (h *Handler) Register(private, admin gin.IRoutes) {
	private.GET("/templates", httpx.Handle(h.list))
	admin.GET("/templates", httpx.Handle(h.listAll))
	admin.POST("/templates", httpx.Handle(h.create))
	admin.PUT("/templates/:id", httpx.Handle(h.update))
}

// @Summary  List the templates offered for new events
// @Tags     Templates
// @Security Session
// @Success  200 {object} httpx.Data[[]Template]
// @Router   /templates [get]
func (h *Handler) list(c *gin.Context) error { return h.answer(c, false) }

// @Summary  List every template
// @Tags     Admin
// @Security Session
// @Success  200 {object} httpx.Data[[]Template]
// @Failure  404 {object} httpx.ErrorBody
// @Router   /admin/templates [get]
func (h *Handler) listAll(c *gin.Context) error { return h.answer(c, true) }

func (h *Handler) answer(c *gin.Context, all bool) error {
	list, err := h.service.List(c.Request.Context(), all)
	if err != nil {
		return err
	}
	return httpx.OK(c, list)
}

// @Summary  Create a template
// @Tags     Admin
// @Security Session
// @Param    body body Input true "Template"
// @Success  201 {object} httpx.Data[Template]
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /admin/templates [post]
func (h *Handler) create(c *gin.Context) error {
	t, err := h.save(c, nil)
	if err != nil {
		return err
	}
	return httpx.Created(c, t)
}

// @Summary  Replace a template
// @Description Existing events keep their own copy of the design.
// @Tags     Admin
// @Security Session
// @Param    id path string true "Template ID"
// @Param    body body Input true "Template"
// @Success  200 {object} httpx.Data[Template]
// @Failure  404 {object} httpx.ErrorBody
// @Failure  409 {object} httpx.ErrorBody
// @Failure  422 {object} httpx.ErrorBody
// @Router   /admin/templates/{id} [put]
func (h *Handler) update(c *gin.Context) error {
	id, err := httpx.PathID(c, "id")
	if err != nil {
		return err
	}
	t, err := h.save(c, &id)
	if err != nil {
		return err
	}
	return httpx.OK(c, t)
}

var keyPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (h *Handler) save(c *gin.Context, id *uuid.UUID) (Template, error) {
	var in Input
	if err := httpx.BindJSON(c, &in); err != nil {
		return Template{}, err
	}
	if !keyPattern.MatchString(in.Key) {
		return Template{}, httpx.Invalid(httpx.FieldError{Field: "key", Code: "key"})
	}
	t, err := h.service.Save(c.Request.Context(), id, in)
	if errors.Is(err, database.ErrNotFound) {
		err = httpx.ErrNotFound
	}
	return t, err
}
