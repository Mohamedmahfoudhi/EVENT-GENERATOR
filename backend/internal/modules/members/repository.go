package members

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"instantevent/internal/modules/auth"
	"instantevent/internal/modules/files"
	"instantevent/internal/modules/organizations"
	"instantevent/internal/modules/rbac"
	"instantevent/internal/modules/users"
	"instantevent/internal/platform/database"
)

const (
	memberConstraint     = "organization_members_organization_user_key"
	invitationConstraint = "organization_invitations_pending_key"
)

type Repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

type accessRow struct {
	OrganizationID uuid.UUID
	MemberID       uuid.UUID
	Name           string
	LogoKey        string
	Status         string
	Role           rbac.RoleKey
	PermissionKey  rbac.Permission
}

const accessQuery = `
	SELECT m.organization_id, m.id AS member_id, o.name, o.logo_key, o.status, r.key AS role, rp.permission_key
	FROM organization_members m
	JOIN organizations o ON o.id = m.organization_id
	JOIN roles r ON r.id = m.role_id
	LEFT JOIN role_permissions rp ON rp.role_id = r.id
	WHERE m.user_id = ?`

// ResolveAccess implements rbac.AccessResolver.
func (r *Repository) ResolveAccess(ctx context.Context, orgID, userID uuid.UUID) (rbac.Access, error) {
	var rows []accessRow
	err := database.Conn(ctx, r.db).Raw(accessQuery+` AND m.organization_id = ?`, userID, orgID).Scan(&rows).Error
	if err != nil {
		return rbac.Access{}, err
	}
	if len(rows) == 0 {
		return rbac.Access{}, database.ErrNotFound
	}
	a := rbac.Access{OrganizationID: orgID, UserID: userID, MemberID: rows[0].MemberID, Role: rows[0].Role,
		Suspended: rows[0].Status != organizations.StatusActive}
	for _, row := range rows {
		a.Permissions = append(a.Permissions, row.PermissionKey)
	}
	return a, nil
}

// ForUser implements auth.Memberships.
func (r *Repository) ForUser(ctx context.Context, userID uuid.UUID) ([]auth.Membership, error) {
	var rows []accessRow
	err := database.Conn(ctx, r.db).Raw(accessQuery+` ORDER BY lower(o.name), o.id, rp.permission_key`, userID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	list := []auth.Membership{}
	for _, row := range rows {
		if len(list) == 0 || list[len(list)-1].OrganizationID != row.OrganizationID {
			list = append(list, auth.Membership{OrganizationID: row.OrganizationID, Name: row.Name,
				LogoURL: files.URL(row.LogoKey), Status: row.Status, Role: row.Role})
		}
		last := &list[len(list)-1]
		last.Permissions = append(last.Permissions, row.PermissionKey)
	}
	return list, nil
}

func (r *Repository) create(ctx context.Context, m *Member) error {
	return database.Conn(ctx, r.db).Create(m).Error
}

func (r *Repository) memberQuery(ctx context.Context, orgID uuid.UUID) *gorm.DB {
	return database.Conn(ctx, r.db).Table("organization_members m").
		Select("m.id, m.user_id, u.full_name, u.email, r.key AS role, m.created_at AS joined_at").
		Joins("JOIN users u ON u.id = m.user_id").Joins("JOIN roles r ON r.id = m.role_id").
		Where("m.organization_id = ?", orgID)
}

func (r *Repository) list(ctx context.Context, orgID uuid.UUID, page, perPage int) ([]MemberResponse, int64, error) {
	var total int64
	if err := database.Conn(ctx, r.db).Model(&Member{}).Where("organization_id = ?", orgID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []MemberResponse
	err := r.memberQuery(ctx, orgID).Scopes(database.Paginate(page, perPage)).
		Order("r.position, lower(u.full_name), m.id").Scan(&list).Error
	return list, total, err
}

func (r *Repository) member(ctx context.Context, orgID, memberID uuid.UUID) (MemberResponse, error) {
	var m MemberResponse
	err := r.memberQuery(ctx, orgID).Where("m.id = ?", memberID).Take(&m).Error
	return m, err
}

func (r *Repository) emailIsMember(ctx context.Context, orgID uuid.UUID, email string) (bool, error) {
	var n int64
	err := r.memberQuery(ctx, orgID).Where("lower(u.email) = ?", email).Count(&n).Error
	return n > 0, err
}

// countActiveAdmins ignores disabled accounts, which could not manage the organization.
func (r *Repository) countActiveAdmins(ctx context.Context, orgID uuid.UUID) (int64, error) {
	var n int64
	err := r.memberQuery(ctx, orgID).Where("r.key = ? AND u.status = ?", rbac.OrganizationAdmin, users.StatusActive).Count(&n).Error
	return n, err
}

func (r *Repository) setRole(ctx context.Context, orgID, memberID, roleID uuid.UUID) error {
	return database.Conn(ctx, r.db).Model(&Member{}).Where("organization_id = ? AND id = ?", orgID, memberID).
		Update("role_id", roleID).Error
}

func (r *Repository) delete(ctx context.Context, orgID, memberID uuid.UUID) error {
	return database.Conn(ctx, r.db).Where("organization_id = ? AND id = ?", orgID, memberID).Delete(&Member{}).Error
}

func (r *Repository) createInvitation(ctx context.Context, i *Invitation) error {
	return database.Conn(ctx, r.db).Create(i).Error
}

func (r *Repository) pending(ctx context.Context) *gorm.DB {
	return database.Conn(ctx, r.db).Table("organization_invitations i").
		Where("i.accepted_at IS NULL AND i.revoked_at IS NULL")
}

func (r *Repository) listInvitations(ctx context.Context, orgID uuid.UUID, now time.Time) ([]InvitationResponse, error) {
	list := []InvitationResponse{}
	err := r.pending(ctx).Select("i.id, i.email, r.key AS role, i.created_at, i.expires_at, i.expires_at <= ? AS expired", now).
		Joins("JOIN roles r ON r.id = i.role_id").Where("i.organization_id = ?", orgID).
		Order("i.created_at DESC").Limit(200).Scan(&list).Error
	return list, err
}

func (r *Repository) invitation(ctx context.Context, orgID, id uuid.UUID) (Invitation, error) {
	var i Invitation
	err := r.pending(ctx).Where("i.organization_id = ? AND i.id = ?", orgID, id).Take(&i).Error
	return i, err
}

// revokeExpired frees the address for a new invitation.
func (r *Repository) revokeExpired(ctx context.Context, orgID uuid.UUID, email string, now time.Time) error {
	return database.Conn(ctx, r.db).Model(&Invitation{}).
		Where("organization_id = ? AND lower(email) = ? AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at <= ?", orgID, email, now).
		Update("revoked_at", now).Error
}

// updatePending changes an invitation only while it is still pending.
func (r *Repository) updatePending(ctx context.Context, orgID, id uuid.UUID, values map[string]any) error {
	res := database.Conn(ctx, r.db).Model(&Invitation{}).
		Where("organization_id = ? AND id = ? AND accepted_at IS NULL AND revoked_at IS NULL", orgID, id).Updates(values)
	if res.Error == nil && res.RowsAffected == 0 {
		return database.ErrNotFound
	}
	return res.Error
}

type openInvitation struct {
	Invitation
	OrganizationName string
	Role             rbac.RoleKey
}

// openByToken finds a usable invitation in an active organization. With lock, the row stays locked.
func (r *Repository) openByToken(ctx context.Context, hash []byte, now time.Time, lock bool) (openInvitation, error) {
	q := r.pending(ctx).Select("i.*, o.name AS organization_name, r.key AS role").
		Joins("JOIN organizations o ON o.id = i.organization_id").Joins("JOIN roles r ON r.id = i.role_id").
		Where("i.token_hash = ? AND i.expires_at > ? AND o.status = ?", hash, now, organizations.StatusActive)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: "i"}})
	}
	var i openInvitation
	err := q.Take(&i).Error
	return i, err
}
