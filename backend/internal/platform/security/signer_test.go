package security

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSigner(t *testing.T) {
	s, id := NewSigner("secret-one"), uuid.New()
	code := s.Code("ticket", id)
	if got, ok := s.OpenCode("ticket", " "+code+"\n"); !ok || got != id {
		t.Fatalf("a genuine code is refused: %q", code)
	}
	if s.Token("ticket", id) == s.Token("booking", id) {
		t.Error("two purposes share a token")
	}
	other := s.Code("ticket", uuid.New())
	mixed := strings.Split(other, ".")[0] + "." + strings.Split(code, ".")[1]
	for name, bad := range map[string]string{"empty": "", "garbage": "x.y", "no token": strings.Split(code, ".")[0],
		"another ID": mixed, "changed": code[:len(code)-2] + "AA", "another secret": NewSigner("secret-two").Code("ticket", id),
		"another purpose": s.Code("booking", id), "a URL": "https://example.tn/" + code} {
		if _, ok := s.OpenCode("ticket", bad); ok {
			t.Errorf("%s: accepted", name)
		}
	}
}
