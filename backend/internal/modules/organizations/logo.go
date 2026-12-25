package organizations

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg" // decoder
	"image/png"
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // decoder

	"instantevent/internal/platform/httpx"
)

const (
	MaxLogoBytes  = 2 << 20
	maxLogoPixels = 4000 // per side, checked before the image is decoded
	logoSize      = 512
)

var (
	errLogoType = httpx.NewError(http.StatusUnsupportedMediaType, "unsupported_image", "Use a PNG, JPEG or WebP image.")
	errLogoSize = httpx.NewError(http.StatusRequestEntityTooLarge, "image_too_large", "The image must be at most 2 MB and 4000 pixels per side.")
)

// normalizeLogo decodes the upload and writes a new PNG of at most 512 pixels per side.
// Nothing from the original file survives except its pixels.
func normalizeLogo(data []byte) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, errLogoType
	}
	if cfg.Width > maxLogoPixels || cfg.Height > maxLogoPixels || cfg.Width < 1 || cfg.Height < 1 {
		return nil, errLogoSize
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errLogoType
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if longest := max(w, h); longest > logoSize {
		w, h = max(1, w*logoSize/longest), max(1, h*logoSize/longest)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, fmt.Errorf("encode logo: %w", err)
	}
	return out.Bytes(), nil
}
