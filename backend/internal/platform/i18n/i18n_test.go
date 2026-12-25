package i18n

import (
	"testing"
	"time"
)

func TestPeriod(t *testing.T) {
	start := time.Date(2027, 2, 28, 23, 30, 0, 0, time.UTC) // already 1 March in Tunis
	for locale, want := range map[string]string{
		"fr": "1 mars 2027, 00:30 – 02:30", "ar": "1 مارس 2027, 00:30 – 02:30", "en": "1 March 2027, 00:30 – 02:30",
	} {
		if got := Period(start, start.Add(2*time.Hour), "Africa/Tunis", locale); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	if got := Period(start, start.Add(26*time.Hour), "Africa/Tunis", "en"); got != "1 March 2027, 00:30 – 2 March 2027, 02:30" {
		t.Errorf("got %q", got)
	}
}

func TestText(t *testing.T) {
	if (Text{"de": "x"}).Valid(10) || (Text{"ar": "مؤتمر"}).Valid(4) || !(Text{"ar": "مؤتمر"}).Valid(5) {
		t.Error("wrong validation of languages or lengths")
	}
	if got := (Text{"fr": " a ", "ar": "  "}).Clean(); len(got) != 1 || got["fr"] != "a" {
		t.Errorf("got %v", got)
	}
	if got := (Text{"ar": "ب"}).Pick("en", "fr"); got != "ب" {
		t.Errorf("no fallback: %q", got)
	}
}
