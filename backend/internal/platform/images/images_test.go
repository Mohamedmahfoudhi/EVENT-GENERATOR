package images

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func jpegOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestNormalize(t *testing.T) {
	const payload = "<script>alert(1)</script>"
	out, err := Normalize(append(jpegOf(t, 1024, 256), payload...), 512)
	if err != nil {
		t.Fatal(err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out.Data))
	if err != nil || format != "jpeg" || out.Ext != "jpg" {
		t.Fatalf("format %q, ext %q, err %v", format, out.Ext, err)
	}
	if cfg.Width != 512 || cfg.Height != 128 {
		t.Errorf("got %dx%d, want 512x128", cfg.Width, cfg.Height)
	}
	if bytes.Contains(out.Data, []byte(payload)) {
		t.Error("trailing payload survived")
	}
}

func TestNormalizeKeepsTransparency(t *testing.T) {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 10, 10)))
	out, err := Normalize(b.Bytes(), 512)
	if err != nil || out.Ext != "png" {
		t.Fatalf("ext %q, err %v", out.Ext, err)
	}
}

func TestNormalizeRejects(t *testing.T) {
	if _, err := Normalize([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), 512); !errors.Is(err, ErrType) {
		t.Errorf("svg: %v", err)
	}
	if _, err := Normalize(jpegOf(t, maxPixels+1, 1), 512); !errors.Is(err, ErrSize) {
		t.Errorf("oversized: %v", err)
	}
	if _, err := Normalize(jpegOf(t, 100, 100)[:200], 512); !errors.Is(err, ErrType) {
		t.Errorf("truncated: %v", err)
	}
}
