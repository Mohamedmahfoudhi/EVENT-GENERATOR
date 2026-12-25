package notifications

import (
	"strings"
	"testing"
)

func TestRenderEveryTemplateInEveryLocale(t *testing.T) {
	r, err := NewRenderer("https://instantevent.tn")
	if err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en", "fr", "ar"} {
		for _, tpl := range []Template{VerifyEmail, AccountExists, ResetPassword, Invitation} {
			msg, err := r.Render(Email{To: "a@b.tn", Locale: locale, Template: tpl, Path: "/x?token=abc",
				Data: map[string]string{"name": "Amira", "organization": "ATIC", "inviter": "Sami"}})
			if err != nil {
				t.Fatalf("%s/%s: %v", locale, tpl, err)
			}
			for _, part := range []string{msg.Subject, msg.HTML, msg.Text} {
				if part == "" || strings.ContainsAny(strings.Split(part, "<style")[0], "{}") {
					t.Errorf("%s/%s: empty text or unfilled placeholder in %q", locale, tpl, part)
				}
			}
			if !strings.Contains(msg.HTML, `href="https://instantevent.tn/x?token=abc"`) || !strings.Contains(msg.Text, "/x?token=abc") {
				t.Errorf("%s/%s: link missing", locale, tpl)
			}
			if rtl := strings.Contains(msg.HTML, `dir="rtl"`); rtl != (locale == "ar") {
				t.Errorf("%s/%s: wrong direction", locale, tpl)
			}
		}
	}
}

func TestRenderEscapesUserInput(t *testing.T) {
	r, _ := NewRenderer("https://instantevent.tn")
	msg, err := r.Render(Email{Locale: "en", Template: Invitation, Data: map[string]string{
		"organization": `<script>alert(1)</script>`, "inviter": "x"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(msg.HTML, "<script>") {
		t.Fatal("organization name was not escaped")
	}
}

func TestRenderRejectsUnknownInput(t *testing.T) {
	r, _ := NewRenderer("https://instantevent.tn")
	if _, err := r.Render(Email{Locale: "de", Template: VerifyEmail}); err == nil {
		t.Error("unknown locale accepted")
	}
	if _, err := r.Render(Email{Locale: "en", Template: "nope"}); err == nil {
		t.Error("unknown template accepted")
	}
}
