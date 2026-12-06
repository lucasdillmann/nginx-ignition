package ratelimit

import (
	"context"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
)

type Commands interface {
	Delete(ctx context.Context, id uuid.UUID) error
	Get(ctx context.Context, id uuid.UUID) (*RateLimit, error)
	List(
		ctx context.Context,
		pageSize, pageNumber int,
		searchTerms *string,
		enabledOnly *bool,
	) (*pagination.Page[RateLimit], error)
	Save(ctx context.Context, rateLimit *RateLimit) error
	Exists(ctx context.Context, id uuid.UUID) (bool, error)
	IsEnabled(ctx context.Context, id uuid.UUID) (bool, error)
	GetAllInUse(ctx context.Context) ([]RateLimit, error)
	InUseByID(ctx context.Context, id uuid.UUID) (bool, error)
}
