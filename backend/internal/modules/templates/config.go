// Package templates holds the design of event pages. A design is data: a theme and a list of known
// sections. It can never contain code or markup, and every write goes through Config.Check.
package templates

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/google/uuid"

	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/i18n"
)

type Config struct {
	Theme    Theme     `json:"theme"`
	Layout   string    `json:"layout" validate:"required,oneof=stacked columns"`
	Sections []Section `json:"sections" validate:"max=20,dive"`
}

type Theme struct {
	Primary    string `json:"primary" validate:"required,len=7,hexcolor"`
	Accent     string `json:"accent" validate:"required,len=7,hexcolor"`
	Background string `json:"background" validate:"required,len=7,hexcolor"`
	Text       string `json:"text" validate:"required,len=7,hexcolor"`
	Font       string `json:"font" validate:"required,oneof=kufi readex amiri cairo"`
	Radius     string `json:"radius" validate:"required,oneof=none small large"`
}

type Section struct {
	Type    string `json:"type" validate:"required"`
	Visible bool   `json:"visible"`
	Variant string `json:"variant" validate:"required"`
	// Title and Text replace the default texts of the section.
	Title   i18n.Text  `json:"title" validate:"loc=120"`
	Text    i18n.Text  `json:"text" validate:"loc=2000"`
	ImageID *uuid.UUID `json:"image_id"`
}

// variants lists the sections that exist and the ways each one can be drawn.
var variants = map[string][]string{
	"header":      {"bar", "centered"},
	"hero":        {"split", "cover", "centered", "poster"},
	"description": {"plain", "large"},
	"agenda":      {"timeline", "compact"},
	"speakers":    {"grid", "list"},
	"venue":       {"plain", "band"},
	"sponsors":    {"logos", "names"},
	"tickets":     {"cards", "list"},
	"contact":     {"plain", "band"},
	"footer":      {"plain", "band"},
}

var withImage = []string{"header", "hero"}

// Readability limits from WCAG 2.2. Text is stricter because softer shades are derived from it.
const (
	minTextContrast    = 7
	minPrimaryContrast = 4.5
)

// Check applies the rules that validation tags cannot express. The tags must have passed.
func (c Config) Check() error {
	var problems []httpx.FieldError
	add := func(field, code string) { problems = append(problems, httpx.FieldError{Field: field, Code: code}) }

	if contrast(c.Theme.Text, c.Theme.Background) < minTextContrast {
		add("theme.text", "contrast")
	}
	if contrast(c.Theme.Primary, c.Theme.Background) < minPrimaryContrast {
		add("theme.primary", "contrast")
	}
	seen := map[string]bool{}
	for i, s := range c.Sections {
		field := "sections[" + strconv.Itoa(i) + "]"
		allowed, known := variants[s.Type]
		switch {
		case !known:
			add(field+".type", "unknown")
			continue
		case seen[s.Type]:
			add(field+".type", "duplicate")
		case !slices.Contains(allowed, s.Variant):
			add(field+".variant", "unknown")
		case s.ImageID != nil && !slices.Contains(withImage, s.Type):
			add(field+".image_id", "not_allowed")
		}
		seen[s.Type] = true
	}
	if len(seen) != len(variants) {
		add("sections", "incomplete")
	} else if c.Sections[0].Type != "header" || c.Sections[len(c.Sections)-1].Type != "footer" {
		add("sections", "order")
	}
	if len(problems) > 0 {
		return httpx.Invalid(problems...)
	}
	return nil
}

// ImageIDs lists the images the design uses.
func (c Config) ImageIDs() []*uuid.UUID {
	var ids []*uuid.UUID
	for _, s := range c.Sections {
		if s.ImageID != nil {
			ids = append(ids, s.ImageID)
		}
	}
	return ids
}

func (c Config) Value() (driver.Value, error) {
	b, err := json.Marshal(c)
	return string(b), err
}

func (c *Config) Scan(src any) error {
	switch v := src.(type) {
	case []byte:
		return json.Unmarshal(v, c)
	case string:
		return json.Unmarshal([]byte(v), c)
	}
	return fmt.Errorf("cannot read a page configuration from %T", src)
}

func luminance(hex string) float64 {
	v, _ := strconv.ParseUint(hex[1:], 16, 32)
	channel := func(shift uint) float64 {
		c := float64(v>>shift&0xff) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(16) + 0.7152*channel(8) + 0.0722*channel(0)
}

func contrast(a, b string) float64 {
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}
