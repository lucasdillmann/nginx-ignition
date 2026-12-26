package cache

import (
	"context"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/coreerror"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/i18n"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pathvalidator"
)

type service struct {
	repository    Repository
	pathValidator *pathvalidator.Validator
}

func newCommands(repository Repository, pathValidator *pathvalidator.Validator) Commands {
	return &service{
		repository:    repository,
		pathValidator: pathValidator,
	}
}

func (s *service) Save(ctx context.Context, c *Cache) error {
	if err := newValidator(s.pathValidator).validate(ctx, c); err != nil {
		return err
	}

	return s.repository.Save(ctx, c)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	inUse, err := s.repository.InUseByID(ctx, id)
	if err != nil {
		return err
	}

	if inUse {
		return coreerror.New(i18n.M(ctx, i18n.K.CoreCacheInUse), true)
	}

	return s.repository.DeleteByID(ctx, id)
}

func (s *service) Get(ctx context.Context, id uuid.UUID) (*Cache, error) {
	return s.repository.FindByID(ctx, id)
}

func (s *service) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	return s.repository.ExistsByID(ctx, id)
}

func (s *service) List(
	ctx context.Context,
	pageSize,
	pageNumber int,
	searchTerms *string,
) (*pagination.Page[Cache], error) {
	return s.repository.FindPage(ctx, pageNumber, pageSize, searchTerms)
}

func (s *service) GetAllInUse(ctx context.Context) ([]Cache, error) {
	return s.repository.FindAllInUse(ctx)
}
