package templates

import (
	"math"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func valid() Config {
	c := Config{Theme: Theme{Primary: "#0b57a4", Accent: "#f2b632", Background: "#ffffff", Text: "#10243e", Font: "kufi", Radius: "small"}, Layout: "columns"}
	for _, t := range []string{"header", "hero", "description", "agenda", "speakers", "tickets", "venue", "sponsors", "contact", "footer"} {
		c.Sections = append(c.Sections, Section{Type: t, Visible: true, Variant: variants[t][0]})
	}
	return c
}

func TestCheck(t *testing.T) {
	if err := valid().Check(); err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	for name, change := range map[string]func(*Config){
		"pale text":             func(c *Config) { c.Theme.Text = "#999999" },
		"pale main color":       func(c *Config) { c.Theme.Primary = "#ffee00" },
		"unknown section":       func(c *Config) { c.Sections[2].Type = "script" },
		"unknown variant":       func(c *Config) { c.Sections[2].Variant = "poster" },
		"duplicate section":     func(c *Config) { c.Sections[2] = c.Sections[3] },
		"missing section":       func(c *Config) { c.Sections = slices.Delete(c.Sections, 2, 3) },
		"no section":            func(c *Config) { c.Sections = nil },
		"header not first":      func(c *Config) { c.Sections[0], c.Sections[1] = c.Sections[1], c.Sections[0] },
		"footer not last":       func(c *Config) { c.Sections[8], c.Sections[9] = c.Sections[9], c.Sections[8] },
		"image without support": func(c *Config) { c.Sections[2].ImageID = &id },
	} {
		c := valid()
		change(&c)
		if c.Check() == nil {
			t.Errorf("%s is accepted", name)
		}
	}
	c := valid()
	c.Sections[2], c.Sections[5] = c.Sections[5], c.Sections[2]
	c.Sections[4].Visible = false
	c.Sections[1].ImageID = &id
	if err := c.Check(); err != nil {
		t.Errorf("a reordered page is refused: %v", err)
	}
}

func TestContrast(t *testing.T) {
	for pair, want := range map[[2]string]float64{{"#000000", "#ffffff"}: 21, {"#777777", "#ffffff"}: 4.48, {"#123456", "#123456"}: 1} {
		if got := contrast(pair[0], pair[1]); math.Abs(got-want) > 0.01 {
			t.Errorf("%v: %.2f, want %.2f", pair, got, want)
		}
	}
}
