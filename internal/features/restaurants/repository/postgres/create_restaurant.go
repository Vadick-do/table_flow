package restaurants_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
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
