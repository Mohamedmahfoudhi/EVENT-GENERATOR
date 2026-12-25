package users

import (
	"context"
	"strings"

	"github.com/google/uuid"
)

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) UpdateProfile(ctx context.Context, id uuid.UUID, in UpdateProfileRequest) (User, error) {
	if err := s.repo.UpdateProfile(ctx, id, strings.TrimSpace(in.FullName), in.Locale); err != nil {
		return User{}, err
	}
	return s.repo.ByID(ctx, id)
}
