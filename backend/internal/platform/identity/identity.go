// Package identity carries the current request and signed-in user through context.Context.
package identity

import (
	"context"

	"github.com/google/uuid"
)

// Request describes the HTTP request being served.
type Request struct {
	ID        string
	IP        string
	UserAgent string
}

// Principal is the authenticated user.
type Principal struct {
	UserID       uuid.UUID
	SessionID    uuid.UUID
	Email        string
	Locale       string
	IsSuperAdmin bool
}

type requestKey struct{}
type principalKey struct{}

func WithRequest(ctx context.Context, r Request) context.Context {
	return context.WithValue(ctx, requestKey{}, r)
}

func RequestFrom(ctx context.Context) Request {
	r, _ := ctx.Value(requestKey{}).(Request)
	return r
}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}
