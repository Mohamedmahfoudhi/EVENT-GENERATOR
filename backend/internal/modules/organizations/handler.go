package organizations

import (
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"

	"instantevent/internal/modules/rbac"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
	"instantevent/internal/platform/storage"
)

// LogoRoute is excluded from the global body limit because it applies its own.
const LogoRoute = "/api/v1/organizations/:orgId/logo"

type Handler struct {
	service *Service
	storage storage.Storage
}

func NewHandler(s *Service, st storage.Storage) *Handler { return &Handler{service: s, storage: st} }

// Register takes a signed-in group, and a group that also verified the membership.
func (h *Handler) Register(private, org gin.IRoutes, g *rbac.Guard) {
	private.POST("/organizations", httpx.Handle(h.create))
	org.GET("", g.Require(rbac.OrganizationView), httpx.Handle(h.get))
	org.PUT("", g.Require(rbac.OrganizationUpdate), httpx.Handle(h.update))
	org.PUT("/logo", g.Require(rbac.OrganizationUpdate), httpx.Handle(h.setLogo))
	org.DELETE("/logo", g.Require(rbac.OrganizationUpdate), httpx.Handle(h.removeLogo))
}

func (h *Handler) RegisterPublic(r gin.IRoutes) {
	r.GET("/files/*key", httpx.Handle(h.file))
}

// @Summary		Create an organization
// @Description	The creator becomes its first Organization Admin.
// @Tags			Organizations
// @Security		Session
// @Param			body	body		CreateRequest	true	"Organization"
// @Success		201		{object}	httpx.Data[Response]
// @Failure		422		{object}	httpx.ErrorBody
// @Router			/organizations [post]
func (h *Handler) create(c *gin.Context) error {
	var in CreateRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	p, _ := identity.PrincipalFrom(c.Request.Context())
	org, err := h.service.Create(c.Request.Context(), p.UserID, in)
	if err != nil {
		return err
	}
	return httpx.Created(c, NewResponse(org))
}

// @Summary	Get an organization
// @Tags		Organizations
// @Security	Session
// @Param		orgId	path		string	true	"Organization ID"
// @Success	200		{object}	httpx.Data[Response]
// @Failure	404		{object}	httpx.ErrorBody
// @Router		/organizations/{orgId} [get]
func (h *Handler) get(c *gin.Context) error {
	org, err := h.service.Get(c.Request.Context(), rbac.AccessFrom(c).OrganizationID)
	if err != nil {
		return err
	}
	return httpx.OK(c, NewResponse(org))
}

// @Summary	Replace the organization profile
// @Tags		Organizations
// @Security	Session
// @Param		orgId	path		string			true	"Organization ID"
// @Param		body	body		ProfileRequest	true	"Profile"
// @Success	200		{object}	httpx.Data[Response]
// @Failure	403		{object}	httpx.ErrorBody
// @Failure	404		{object}	httpx.ErrorBody
// @Failure	422		{object}	httpx.ErrorBody
// @Router		/organizations/{orgId} [put]
func (h *Handler) update(c *gin.Context) error {
	var in ProfileRequest
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	org, err := h.service.UpdateProfile(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, in)
	if err != nil {
		return err
	}
	return httpx.OK(c, NewResponse(org))
}

// @Summary		Upload the organization logo
// @Description	PNG, JPEG or WebP, 2 MB at most. It is resized and stored as PNG.
// @Tags			Organizations
// @Security		Session
// @Accept			multipart/form-data
// @Param			orgId	path		string	true	"Organization ID"
// @Param			file	formData	file	true	"Image"
// @Success		200		{object}	httpx.Data[Response]
// @Failure		403		{object}	httpx.ErrorBody
// @Failure		413		{object}	httpx.ErrorBody
// @Failure		415		{object}	httpx.ErrorBody
// @Router			/organizations/{orgId}/logo [put]
func (h *Handler) setLogo(c *gin.Context) error {
	// Leave room for the multipart headers.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxLogoBytes+16<<10)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return errLogoSize
		}
		return httpx.Invalid(httpx.FieldError{Field: "file", Code: "required"})
	}
	defer file.Close()
	if header.Size > MaxLogoBytes {
		return errLogoSize
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	org, err := h.service.SetLogo(c.Request.Context(), rbac.AccessFrom(c).OrganizationID, data)
	if err != nil {
		return err
	}
	return httpx.OK(c, NewResponse(org))
}

// @Summary	Remove the organization logo
// @Tags		Organizations
// @Security	Session
// @Param		orgId	path		string	true	"Organization ID"
// @Success	200		{object}	httpx.Data[Response]
// @Failure	403		{object}	httpx.ErrorBody
// @Router		/organizations/{orgId}/logo [delete]
func (h *Handler) removeLogo(c *gin.Context) error {
	org, err := h.service.RemoveLogo(c.Request.Context(), rbac.AccessFrom(c).OrganizationID)
	if err != nil {
		return err
	}
	return httpx.OK(c, NewResponse(org))
}

// Only logos are public. Any other key in the bucket stays unreachable.
var publicKey = regexp.MustCompile(`^/(organizations/[0-9a-f-]{36}/logo/[0-9a-f-]{36}\.png)$`)

// @Summary	Get a public file
// @Tags		Files
// @Produce	png
// @Param		key	path		string	true	"File key"
// @Success	200	{file}		file
// @Failure	404	{object}	httpx.ErrorBody
// @Router		/files/{key} [get]
func (h *Handler) file(c *gin.Context) error {
	m := publicKey.FindStringSubmatch(c.Param("key"))
	if m == nil {
		return httpx.ErrNotFound
	}
	obj, err := h.storage.Get(c.Request.Context(), m[1])
	if errors.Is(err, storage.ErrNotFound) {
		return httpx.ErrNotFound
	}
	if err != nil {
		return err
	}
	defer obj.Body.Close()
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.DataFromReader(http.StatusOK, obj.Size, "image/png", obj.Body, nil)
	return nil
}
