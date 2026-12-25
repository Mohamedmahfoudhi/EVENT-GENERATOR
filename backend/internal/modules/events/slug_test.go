package events

import (
	"strings"
	"testing"
)

func TestSlugify(t *testing.T) {
	for title, want := range map[string]string{
		"AI Conference Tunisia 2027":             "ai-conference-tunisia-2027",
		"  Séminaire : l'économie numérique !! ": "seminaire-l-economie-numerique",
		"Cœur & réseau":                          "coeur-reseau",
		"ملتقى تونس ٢٠٢٧":                        "mltka-touns-2027",
		"Admin":                                  "event-admin",
		"🎉":                                      "event-",
		"IA":                                     "event-ia",
		strings.Repeat("abcdefghi ", 20):         strings.TrimSuffix(strings.Repeat("abcdefghi-", 8), "-"),
	} {
		got := Slugify(title)
		if got != want && !(strings.HasSuffix(want, "-") && strings.HasPrefix(got, want)) {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
		if p := slugProblem(got); p != "" {
			t.Errorf("%q gives a slug that is %s: %q", title, p, got)
		}
		if p := slugProblem(withSuffix(got)); p != "" {
			t.Errorf("%q with a suffix is %s", got, p)
		}
	}
}

func TestSlugProblem(t *testing.T) {
	for slug, want := range map[string]string{
		"ab": "invalid", "Upper": "invalid", "a--b": "invalid", "-abc": "invalid", "a/b/c": "invalid", "été": "invalid",
		strings.Repeat("a", 81): "invalid", "api": "reserved", "react-training": "",
	} {
		if got := slugProblem(slug); got != want {
			t.Errorf("%q: got %q, want %q", slug, got, want)
		}
	}
}

func TestLifecycle(t *testing.T) {
	allowed := map[Status][]Status{
		Draft: {Published}, Published: {Closed, Completed, Cancelled}, Closed: {Published, Completed, Cancelled},
	}
	for _, from := range []Status{Draft, Published, Closed, Completed, Cancelled} {
		for _, to := range []Status{Draft, Published, Closed, Completed, Cancelled} {
			want := false
			for _, s := range allowed[from] {
				want = want || s == to
			}
			if got := canMove(from, to); got != want {
				t.Errorf("%s to %s: %v", from, to, got)
			}
		}
	}
}
