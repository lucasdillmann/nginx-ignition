package ratelimit

import (
	"context"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
)

type Repository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*RateLimit, error)
	ExistsByID(ctx context.Context, id uuid.UUID) (bool, error)
	NameExists(ctx context.Context, name string, excludeID uuid.UUID) (bool, error)
	InUseByID(ctx context.Context, id uuid.UUID) (bool, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
	FindPage(
		ctx context.Context,
		pageNumber, pageSize int,
		searchTerms *string,
		enabledOnly *bool,
	) (*pagination.Page[RateLimit], error)
	FindAllInUse(ctx context.Context) ([]RateLimit, error)
	Save(ctx context.Context, rateLimit *RateLimit) error
}
