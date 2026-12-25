// Package files serves the public pictures kept in the private bucket.
package files

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/storage"
)

// URL returns the public path of a stored picture, or an empty string.
func URL(key string) string {
	if key == "" {
		return ""
	}
	return "/api/v1/files/" + key
}

// Only pictures under these prefixes are public. Any other key in the bucket stays unreachable.
var publicKey = regexp.MustCompile(`^/((?:organizations/[0-9a-f-]{36}/logo|events/[0-9a-f-]{36}/images)/[0-9a-f-]{36}\.(?:png|jpg))$`)

type Handler struct{ storage storage.Storage }

func NewHandler(s storage.Storage) *Handler { return &Handler{storage: s} }

func (h *Handler) Register(r gin.IRoutes) { r.GET("/files/*key", httpx.Handle(h.get)) }

// @Summary  Get a public picture
// @Tags     Files
// @Produce  png,jpeg
// @Param    key path string true "File key"
// @Success  200 {file} file
// @Failure  404 {object} httpx.ErrorBody
// @Router   /files/{key} [get]
func (h *Handler) get(c *gin.Context) error {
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
	contentType := "image/jpeg"
	if strings.HasSuffix(m[1], ".png") {
		contentType = "image/png"
	}
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	c.DataFromReader(http.StatusOK, obj.Size, contentType, obj.Body, nil)
	return nil
}
