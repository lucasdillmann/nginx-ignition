package ratelimit

import (
	"context"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
)

type service struct {
	repository Repository
}

func newCommands(repository Repository) Commands {
	return &service{
		repository: repository,
	}
}

func (s *service) Save(ctx context.Context, rateLimit *RateLimit) error {
	if err := newValidator(s.repository).validate(ctx, rateLimit); err != nil {
		return err
	}

	return s.repository.Save(ctx, rateLimit)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	inUse, err := s.repository.InUseByID(ctx, id)
	if err != nil {
		return err
	}

	if inUse {
		return coreerror.New(i18n.M(ctx, i18n.K.CoreRatelimitInUse), true)
	}

	return s.repository.DeleteByID(ctx, id)
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*RateLimit, error) {
	return s.repository.FindByID(ctx, id)
}

func (s *service) List(
	ctx context.Context,
	pageSize,
	pageNumber int,
	searchTerms *string,
	enabledOnly *bool,
) (*pagination.Page[RateLimit], error) {
	return s.repository.FindPage(ctx, pageNumber, pageSize, searchTerms, enabledOnly)
}

func (s *service) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repository.ExistsByID(ctx, id)
}

func (s *service) IsEnabled(ctx context.Context, id uuid.UUID) (bool, error) {
	rateLimit, err := s.repository.FindByID(ctx, id)
	if err != nil {
		return false, err
	}

	return rateLimit != nil && rateLimit.Enabled, nil
}

func (s *service) GetAllInUse(ctx context.Context) ([]RateLimit, error) {
	return s.repository.FindAllInUse(ctx)
}

func (s *service) InUseByID(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repository.InUseByID(ctx, id)
}
