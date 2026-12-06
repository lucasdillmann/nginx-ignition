package ratelimit

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/ratelimit"
	"github.com/lucasdillmann/nginx-ignition/internal/database/core/constants"
	"github.com/lucasdillmann/nginx-ignition/internal/database/core/database"
)

type repository struct {
	database *database.Database
}

func New(db *database.Database) ratelimit.Repository {
	return &repository{
		database: db,
	}
}

func (r *repository) FindByID(ctx context.Context, id uuid.UUID) (*ratelimit.RateLimit, error) {
	var model rateLimitModel

	err := r.database.Select().
		Model(&model).
		Where(constants.ByIDFilter, id).
		Scan(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	result := toDomain(&model)
	return &result, nil
}

func (r *repository) ExistsByID(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.database.Select().
		Model((*rateLimitModel)(nil)).
		Where(constants.ByIDFilter, id).
		Exists(ctx)
}

func (r *repository) NameExists(
	ctx context.Context,
	name string,
	excludeID uuid.UUID,
) (bool, error) {
	return r.database.Select().
		Model((*rateLimitModel)(nil)).
		Where("LOWER(name) = LOWER(?)", name).
		Where("id != ?", excludeID).
		Exists(ctx)
}

func (r *repository) InUseByID(ctx context.Context, id uuid.UUID) (bool, error) {
	hostExists, err := r.database.Select().
		Table("host_rate_limit").
		Where(byRateLimitIDFilter, id).
		Exists(ctx)
	if err != nil || hostExists {
		return hostExists, err
	}

	return r.database.Select().
		Table("host_route_rate_limit").
		Where(byRateLimitIDFilter, id).
		Exists(ctx)
}

func (r *repository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	_, err := r.database.Delete().
		Model((*rateLimitModel)(nil)).
		Where(constants.ByIDFilter, id).
		Exec(ctx)

	return err
}

func (r *repository) FindPage(
	ctx context.Context,
	pageNumber, pageSize int,
	searchTerms *string,
	enabledOnly *bool,
) (*pagination.Page[ratelimit.RateLimit], error) {
	models := make([]rateLimitModel, 0)

	query := r.database.Select().Model(&models)
	if searchTerms != nil {
		query = query.Where("LOWER(name) LIKE LOWER(?)", "%"+*searchTerms+"%")
	}

	if enabledOnly != nil {
		query = query.Where(enabledFilter, *enabledOnly)
	}

	count, err := query.Count(ctx)
	if err != nil {
		return nil, err
	}

	err = query.
		Limit(int64(pageSize)).
		Offset(int64(pageSize * pageNumber)).
		Order("name").
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ratelimit.RateLimit, 0)
	for _, model := range models {
		result = append(result, toDomain(&model))
	}

	return pagination.New(pageNumber, pageSize, int(count), result), nil
}

func (r *repository) FindAllInUse(ctx context.Context) ([]ratelimit.RateLimit, error) {
	models := make([]rateLimitModel, 0)

	hostSubquery := r.database.
		Select().
		Table("host_rate_limit").
		Column("rate_limit_id")
	routeSubquery := r.database.
		Select().
		Table("host_route_rate_limit").
		Column("rate_limit_id")

	err := r.database.Select().
		Model(&models).
		Where(enabledFilter, true).
		Where("id in (?)", hostSubquery).
		WhereOr("id in (?)", routeSubquery).
		Order("name").
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]ratelimit.RateLimit, 0)
	for _, model := range models {
		result = append(result, toDomain(&model))
	}

	return result, nil
}

func (r *repository) Save(ctx context.Context, rateLimit *ratelimit.RateLimit) error {
	model := toModel(rateLimit)

	exists, err := r.database.Select().
		Model((*rateLimitModel)(nil)).
		Where(constants.ByIDFilter, model.ID).
		Exists(ctx)
	if err != nil {
		return err
	}

	if exists {
		_, err = r.database.Update().Model(&model).Where(constants.ByIDFilter, model.ID).Exec(ctx)
		return err
	}

	_, err = r.database.Insert().Model(&model).Exec(ctx)
	return err
}
