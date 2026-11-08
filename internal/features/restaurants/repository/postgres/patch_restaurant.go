package restaurants_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

func (r *RestaurantsRepository) PatchRestaurant(
	ctx context.Context,
	restaurantID uuid.UUID,
	isQueueOpen *bool,
) (domain.Restaurant, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE table_flow.restaurants
	SET is_queue_open=$2, updated_at=NOW()
	WHERE id=$1
	RETURNING id, name, slug, is_queue_open, avg_dining_duration_min, call_timeout_min, created_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query, restaurantID, isQueueOpen)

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
		return domain.Restaurant{}, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrNotFound)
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
