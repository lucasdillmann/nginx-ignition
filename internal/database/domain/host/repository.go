package host

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/lucasdillmann/nginx-ignition/internal/business/core/pagination"
	"github.com/lucasdillmann/nginx-ignition/internal/business/domain/host"
	"github.com/lucasdillmann/nginx-ignition/internal/database/core/constants"
	"github.com/lucasdillmann/nginx-ignition/internal/database/core/database"
)

const (
	byHostIDFilter       = "host_id = ?"
	byAccessListIDFilter = "access_list_id = ?"
)

type repository struct {
	database *database.Database
}

func New(db *database.Database) host.Repository {
	return &repository{
		database: db,
	}
}

func (r *repository) withHostRelations(query *bun.SelectQuery) *bun.SelectQuery {
	return query.
		Relation("Bindings").
		Relation("Routes").
		Relation("Routes.RateLimits", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Order("sort_order ASC")
		}).
		Relation("RateLimits", func(q *bun.SelectQuery) *bun.SelectQuery {
			return q.Order("sort_order ASC")
		}).
		Relation("VPNs")
}

func (r *repository) FindByID(ctx context.Context, id uuid.UUID) (*host.Host, error) {
	var model hostModel

	err := r.withHostRelations(
		r.database.Select().
			Model(&model).
			Where(constants.ByIDFilter, id),
	).Scan(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return toDomain(&model)
}

func (r *repository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	transaction, err := r.database.Begin()
	if err != nil {
		return err
	}

	//nolint:errcheck
	defer transaction.Rollback()

	_, err = transaction.NewDelete().
		Model((*hostBindingModel)(nil)).
		Where(byHostIDFilter, id).
		Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().
		Table("host_route_rate_limit").
		Where("host_route_id IN (SELECT id FROM host_route WHERE host_id = ?)", id).
		Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().
		Model((*hostRouteModel)(nil)).
		Where(byHostIDFilter, id).
		Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().
		Table("host_rate_limit").
		Where(byHostIDFilter, id).
		Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().
		Model((*hostVpnModel)(nil)).
		Where(byHostIDFilter, id).
		Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().
		Model((*hostModel)(nil)).
		Where(constants.ByIDFilter, id).
		Exec(ctx)
	if err != nil {
		return err
	}

	return transaction.Commit()
}

func (r *repository) Save(ctx context.Context, h *host.Host) error {
	transaction, err := r.database.Begin()
	if err != nil {
		return err
	}

	//nolint:errcheck
	defer transaction.Rollback()

	model, err := toModel(h)
	if err != nil {
		return err
	}

	exists, err := transaction.NewSelect().
		Model((*hostModel)(nil)).
		Where(constants.ByIDFilter, h.ID).
		Exists(ctx)
	if err != nil {
		return err
	}

	if exists {
		err = r.performUpdate(ctx, model, transaction)
	} else {
		err = r.performInsert(ctx, model, transaction)
	}

	if err != nil {
		return err
	}

	return transaction.Commit()
}

func (r *repository) performInsert(
	ctx context.Context,
	model *hostModel,
	transaction bun.Tx,
) error {
	_, err := transaction.NewInsert().Model(model).Exec(ctx)
	if err != nil {
		return err
	}

	return r.saveLinkedModels(ctx, model, transaction)
}

func (r *repository) performUpdate(
	ctx context.Context,
	model *hostModel,
	transaction bun.Tx,
) error {
	_, err := transaction.NewUpdate().Model(model).Where(constants.ByIDFilter, model.ID).Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().Table("host_binding").Where(byHostIDFilter, model.ID).Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().
		Table("host_route_rate_limit").
		Where("host_route_id IN (SELECT id FROM host_route WHERE host_id = ?)", model.ID).
		Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().Table("host_route").Where(byHostIDFilter, model.ID).Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().
		Table("host_rate_limit").
		Where(byHostIDFilter, model.ID).
		Exec(ctx)
	if err != nil {
		return err
	}

	_, err = transaction.NewDelete().Table("host_vpn").Where(byHostIDFilter, model.ID).Exec(ctx)
	if err != nil {
		return err
	}

	return r.saveLinkedModels(ctx, model, transaction)
}

func (r *repository) saveLinkedModels(
	ctx context.Context,
	model *hostModel,
	transaction bun.Tx,
) error {
	if err := r.saveBindings(ctx, model, transaction); err != nil {
		return err
	}

	if err := r.saveRoutes(ctx, model, transaction); err != nil {
		return err
	}

	if err := r.saveHostRateLimits(ctx, model, transaction); err != nil {
		return err
	}

	return r.saveVPNs(ctx, model, transaction)
}

func (r *repository) saveBindings(ctx context.Context, model *hostModel, transaction bun.Tx) error {
	for _, binding := range model.Bindings {
		binding.ID = uuid.New()
		binding.HostID = model.ID

		if _, err := transaction.NewInsert().Model(&binding).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) saveRoutes(ctx context.Context, model *hostModel, transaction bun.Tx) error {
	for _, route := range model.Routes {
		route.ID = uuid.New()
		route.HostID = model.ID

		if _, err := transaction.NewInsert().Model(&route).Exec(ctx); err != nil {
			return err
		}

		if err := r.saveRouteRateLimits(ctx, route.ID, route.RateLimits, transaction); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) saveRouteRateLimits(
	ctx context.Context,
	routeID uuid.UUID,
	rateLimits []hostRouteRateLimitModel,
	transaction bun.Tx,
) error {
	for _, rateLimit := range rateLimits {
		rateLimit.HostRouteID = routeID

		if _, err := transaction.NewInsert().Model(&rateLimit).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) saveHostRateLimits(
	ctx context.Context,
	model *hostModel,
	transaction bun.Tx,
) error {
	for _, rateLimit := range model.RateLimits {
		rateLimit.HostID = model.ID

		if _, err := transaction.NewInsert().Model(&rateLimit).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) saveVPNs(ctx context.Context, model *hostModel, transaction bun.Tx) error {
	for _, vpn := range model.VPNs {
		vpn.HostID = model.ID

		if _, err := transaction.NewInsert().Model(&vpn).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (r *repository) FindPage(
	ctx context.Context,
	pageSize, pageNumber int,
	searchTerms *string,
) (*pagination.Page[host.Host], error) {
	models := make([]hostModel, 0)

	query := r.database.Select().Model(&models)
	if searchTerms != nil && *searchTerms != "" {
		query = query.Where(
			"LOWER(CAST(domain_names AS varchar)) LIKE LOWER(?)",
			"%"+*searchTerms+"%",
		)
	}

	count, err := query.Count(ctx)
	if err != nil {
		return nil, err
	}

	err = r.withHostRelations(query).
		Limit(int64(pageSize)).
		Offset(int64(pageSize * pageNumber)).
		Order("domain_names").
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]host.Host, 0)
	for _, model := range models {
		domain, err := toDomain(&model)
		if err != nil {
			return nil, err
		}

		result = append(result, *domain)
	}

	return pagination.New(pageNumber, pageSize, int(count), result), nil
}

func (r *repository) FindAllEnabled(ctx context.Context) ([]host.Host, error) {
	models := make([]hostModel, 0)

	err := r.withHostRelations(
		r.database.Select().
			Model(&models).
			Where("enabled = ?", true),
	).Scan(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]host.Host, 0)
	for _, model := range models {
		domain, err := toDomain(&model)
		if err != nil {
			return nil, err
		}
		result = append(result, *domain)
	}

	return result, nil
}

func (r *repository) FindDefault(ctx context.Context) (*host.Host, error) {
	var model hostModel

	err := r.withHostRelations(
		r.database.Select().
			Model(&model).
			Where("default_server = ?", true),
	).Scan(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return toDomain(&model)
}

func (r *repository) ExistsByID(ctx context.Context, id uuid.UUID) (bool, error) {
	return r.database.Select().
		Model((*hostModel)(nil)).
		Where(constants.ByIDFilter, id).
		Exists(ctx)
}
