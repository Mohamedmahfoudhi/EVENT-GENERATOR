package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"github.com/google/uuid"
)

// Signer makes unforgeable references to records. Nothing has to be stored: the same ID always gives
// the same value, and nobody can produce it without the secret.
type Signer struct{ secret []byte }

func NewSigner(secret string) *Signer { return &Signer{secret: []byte(secret)} }

// Token proves the right to use a record for one purpose. 128 bits cannot be guessed.
func (s *Signer) Token(purpose string, id uuid.UUID) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(purpose))
	mac.Write([]byte{0})
	mac.Write(id[:])
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:16])
}

func (s *Signer) Check(purpose string, id uuid.UUID, token string) bool {
	return hmac.Equal([]byte(s.Token(purpose, id)), []byte(token))
}

// Code packs an ID and its token in one short text, for a QR code.
func (s *Signer) Code(purpose string, id uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(id[:]) + "." + s.Token(purpose, id)
}

// OpenCode returns the ID of a genuine code.
func (s *Signer) OpenCode(purpose, code string) (uuid.UUID, bool) {
	raw, token, _ := strings.Cut(strings.TrimSpace(code), ".")
	b, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	if err != nil {
		return uuid.Nil, false
	}
	id, err := uuid.FromBytes(b)
	if err != nil || !s.Check(purpose, id, token) {
		return uuid.Nil, false
	}
	return id, true
}
