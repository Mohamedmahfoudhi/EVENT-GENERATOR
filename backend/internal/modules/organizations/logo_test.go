package organizations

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

func TestNormalizeLogo(t *testing.T) {
	const payload = "<script>alert(1)</script>"
	out, err := normalizeLogo(append(jpegOf(t, 1024, 256), payload...))
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("output is not a PNG: %v", err)
	}
	if cfg.Width != 512 || cfg.Height != 128 {
		t.Errorf("got %dx%d, want 512x128", cfg.Width, cfg.Height)
	}
	if bytes.Contains(out, []byte(payload)) {
		t.Error("trailing payload survived")
	}
}

func TestNormalizeLogoRejects(t *testing.T) {
	if _, err := normalizeLogo([]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)); !errors.Is(err, errLogoType) {
		t.Errorf("svg: %v", err)
	}
	if _, err := normalizeLogo(jpegOf(t, 4001, 1)); !errors.Is(err, errLogoSize) {
		t.Errorf("oversized: %v", err)
	}
	if _, err := normalizeLogo(jpegOf(t, 100, 100)[:200]); !errors.Is(err, errLogoType) {
		t.Errorf("truncated: %v", err)
	}
}
