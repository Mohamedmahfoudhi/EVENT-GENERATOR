package organizations

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"instantevent/internal/modules/audit"
	"instantevent/internal/platform/database"
	"instantevent/internal/platform/images"
	"instantevent/internal/platform/storage"
)

// Memberships is implemented by the members module.
type Memberships interface {
	AddFirstAdmin(ctx context.Context, organizationID, userID uuid.UUID) error
}

type Service struct {
	repo        *Repository
	memberships Memberships
	tx          *database.TxManager
	audit       *audit.Recorder
	storage     storage.Storage
}

func NewService(r *Repository, m Memberships, tx *database.TxManager, a *audit.Recorder, s storage.Storage) *Service {
	return &Service{repo: r, memberships: m, tx: tx, audit: a, storage: s}
}

// Create makes the user the first admin of the new organization.
func (s *Service) Create(ctx context.Context, userID uuid.UUID, in CreateRequest) (Organization, error) {
	org := Organization{ID: database.NewID(), Name: strings.TrimSpace(in.Name), Type: in.Type, Country: "TN",
		Status: StatusActive, CreatedBy: &userID}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Create(ctx, &org); err != nil {
			return err
		}
		if err := s.memberships.AddFirstAdmin(ctx, org.ID, userID); err != nil {
			return err
		}
		return s.record(ctx, org.ID, "organization.created", nil)
	})
	return org, err
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (Organization, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) UpdateProfile(ctx context.Context, id uuid.UUID, in ProfileRequest) (Organization, error) {
	trim := strings.TrimSpace
	return s.update(ctx, id, "organization.updated", map[string]any{
		"name": trim(in.Name), "type": in.Type, "description": trim(in.Description), "email": trim(in.Email),
		"phone": trim(in.Phone), "website": trim(in.Website), "address_line": trim(in.AddressLine),
		"city": trim(in.City), "postal_code": trim(in.PostalCode), "country": in.Country,
	}, nil)
}

// SetStatus is reserved for Super Admins. The route enforces it.
func (s *Service) SetStatus(ctx context.Context, id uuid.UUID, status string) (Organization, error) {
	return s.update(ctx, id, "organization.status_changed", map[string]any{"status": status}, map[string]any{"status": status})
}

func (s *Service) SetLogo(ctx context.Context, id uuid.UUID, upload []byte) (Organization, error) {
	logo, err := images.Normalize(upload, 512)
	if err != nil {
		return Organization{}, err
	}
	// A new key per upload lets browsers cache files forever.
	key := "organizations/" + id.String() + "/logo/" + uuid.NewString() + "." + logo.Ext
	if err := s.storage.Put(ctx, key, logo.ContentType, logo.Data); err != nil {
		return Organization{}, err
	}
	org, err := s.replaceLogo(ctx, id, key, "organization.logo_updated")
	if err != nil {
		s.discard(ctx, key)
	}
	return org, err
}

func (s *Service) RemoveLogo(ctx context.Context, id uuid.UUID) (Organization, error) {
	return s.replaceLogo(ctx, id, "", "organization.logo_removed")
}

func (s *Service) replaceLogo(ctx context.Context, id uuid.UUID, key, action string) (Organization, error) {
	var org Organization
	var old string
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		current, err := s.repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		old = current.LogoKey
		org, err = s.update(ctx, id, action, map[string]any{"logo_key": key}, nil)
		return err
	})
	if err == nil && old != "" {
		s.discard(ctx, old)
	}
	return org, err
}

// discard removes a file that nothing references any more. A failure only leaves an orphan.
func (s *Service) discard(ctx context.Context, key string) {
	if err := s.storage.Delete(context.WithoutCancel(ctx), key); err != nil {
		slog.WarnContext(ctx, "orphan file left in storage", "key", key, "error", err)
	}
}

func (s *Service) update(ctx context.Context, id uuid.UUID, action string, values, meta map[string]any) (Organization, error) {
	var org Organization
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Update(ctx, id, values); err != nil {
			return err
		}
		if err := s.record(ctx, id, action, meta); err != nil {
			return err
		}
		var err error
		org, err = s.repo.ByID(ctx, id)
		return err
	})
	return org, err
}

func (s *Service) record(ctx context.Context, id uuid.UUID, action string, meta map[string]any) error {
	return s.audit.Record(ctx, audit.Entry{OrganizationID: id, Action: action, TargetType: "organization", TargetID: id, Metadata: meta})
}
