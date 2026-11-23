package restaurants_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *RestaurantsRepository) CreateRestaurant(
	ctx context.Context,
	restaurant domain.Restaurant,
) (domain.Restaurant, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO table_flow.restaurants (id, name, slug, is_queue_open, avg_dining_duration_min, call_timeout_min, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	RETURNING id, name, slug, is_queue_open, avg_dining_duration_min, call_timeout_min, created_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query,
		restaurant.ID,
		restaurant.Name,
		restaurant.Slug,
		restaurant.IsQueueOpen,
		restaurant.AvgDiningDurationMin,
		restaurant.CallTimeoutMin,
		restaurant.CreatedAt,
		restaurant.UpdatedAt)

	var restaurantModel RestaurantModel
	err := row.Scan(
		&restaurantModel.ID,
		&restaurantModel.Name,
		&restaurantModel.Slug,
		&restaurantModel.IsQueueOpen,
		&restaurantModel.AvgDiningDurationMin,
		&restaurantModel.CallTimeoutMin,
		&restaurantModel.CreatedAt,
		&restaurantModel.UpdatedAt,
	)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Restaurant{}, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrConflict)
	}
	if err != nil {
		return domain.Restaurant{}, fmt.Errorf("scan error: %w", err)
	}

	restaurantDomain := domain.NewRestaurant(
		restaurantModel.ID,
		restaurantModel.Name,
		restaurantModel.Slug,
		restaurantModel.IsQueueOpen,
		restaurantModel.AvgDiningDurationMin,
		restaurantModel.CallTimeoutMin,
		restaurantModel.CreatedAt,
		restaurantModel.UpdatedAt,
	)

	return *restaurantDomain, nil
}
