// Package images turns uploads into clean, bounded pictures.
package images

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // decoder

	"instantevent/internal/platform/httpx"
)

const maxPixels = 6000 // per side, checked before the image is decoded

var (
	ErrType = httpx.NewError(http.StatusUnsupportedMediaType, "unsupported_image", "Use a PNG, JPEG or WebP image.")
	ErrSize = httpx.NewError(http.StatusRequestEntityTooLarge, "image_too_large", "The image file or its dimensions are too large.")
)

type Image struct {
	Data        []byte
	Ext         string // "png" or "jpg"
	ContentType string
}

// Normalize decodes the upload and draws it on a new image of at most maxSide pixels per side.
// Nothing from the original file survives except its pixels. Pictures without transparency
// become JPEG, which is much smaller for photographs.
func Normalize(data []byte, maxSide int) (Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Image{}, ErrType
	}
	if cfg.Width > maxPixels || cfg.Height > maxPixels || cfg.Width < 1 || cfg.Height < 1 || cfg.Width*cfg.Height > 24_000_000 {
		return Image{}, ErrSize
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Image{}, ErrType
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if longest := max(w, h); longest > maxSide {
		w, h = max(1, w*maxSide/longest), max(1, h*maxSide/longest)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	var out bytes.Buffer
	if dst.Opaque() {
		if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 85}); err != nil {
			return Image{}, fmt.Errorf("encode image: %w", err)
		}
		return Image{out.Bytes(), "jpg", "image/jpeg"}, nil
	}
	if err := png.Encode(&out, dst); err != nil {
		return Image{}, fmt.Errorf("encode image: %w", err)
	}
	return Image{out.Bytes(), "png", "image/png"}, nil
}

// ReadUpload reads the "file" part of a multipart request, up to maxBytes.
func ReadUpload(c *gin.Context, maxBytes int64) ([]byte, error) {
	// Leave room for the multipart headers.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+16<<10)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, ErrSize
		}
		return nil, httpx.Invalid(httpx.FieldError{Field: "file", Code: "required"})
	}
	defer file.Close()
	if header.Size > maxBytes {
		return nil, ErrSize
	}
	return io.ReadAll(file)
}
