package rbac

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"instantevent/internal/platform/database"
	"instantevent/internal/platform/httpx"
	"instantevent/internal/platform/identity"
)

const accessKey = "rbac.access"

// AccessResolver finds a user's access to an organization. It returns database.ErrNotFound
// when the user is not a member.
type AccessResolver interface {
	ResolveAccess(ctx context.Context, organizationID, userID uuid.UUID) (Access, error)
}

// Guard protects organization routes.
type Guard struct{ resolver AccessResolver }

func NewGuard(r AccessResolver) *Guard { return &Guard{resolver: r} }

// Membership turns the untrusted :orgId of the URL into a verified Access.
// Non-members get a 404 so that organization IDs cannot be probed.
func (g *Guard) Membership() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		p, ok := identity.PrincipalFrom(ctx)
		if !ok {
			httpx.Fail(c, httpx.ErrUnauthenticated)
			return
		}
		orgID, err := httpx.PathID(c, "orgId")
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		access, err := g.Resolve(ctx, orgID, p.UserID, c.Request.Method)
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		SetAccess(c, access)
		c.Next()
	}
}

// Resolve verifies a membership. Suspended organizations are read-only.
func (g *Guard) Resolve(ctx context.Context, orgID, userID uuid.UUID, method string) (Access, error) {
	access, err := g.resolver.ResolveAccess(ctx, orgID, userID)
	if errors.Is(err, database.ErrNotFound) {
		return access, httpx.ErrNotFound
	}
	if err != nil {
		return access, err
	}
	if access.Suspended && method != http.MethodGet {
		return access, httpx.Forbidden("organization_suspended", "This organization is suspended and read-only.")
	}
	return access, nil
}

func SetAccess(c *gin.Context, a Access) { c.Set(accessKey, a) }

// Require refuses members whose role lacks the permission.
func (g *Guard) Require(p Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !AccessFrom(c).Can(p) {
			httpx.Fail(c, httpx.ErrForbidden)
			return
		}
		c.Next()
	}
}

// AccessFrom returns the verified access. Outside Membership it is empty and allows nothing.
func AccessFrom(c *gin.Context) Access {
	v, _ := c.Get(accessKey)
	a, _ := v.(Access)
	return a
}
