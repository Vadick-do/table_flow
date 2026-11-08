package restaurants_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
)

func (r *RestaurantsRepository) GetSlugInfo(
	ctx context.Context,
	slug string,
) (domain.Restaurant, []domain.Hall, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, name, slug, is_queue_open, avg_dining_duration_min, call_timeout_min, created_at, updated_at
	FROM table_flow.restaurants
	WHERE slug=$1;
	`

	row := r.pool.QueryRow(ctx, query, slug)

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
		return domain.Restaurant{}, []domain.Hall{}, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrNotFound)
	}

	query = `
	SELECT id, restaurant_id, name, is_active, created_at, updated_at
	FROM table_flow.halls
	WHERE restaurant_id=$1 AND is_active=TRUE
	ORDER BY name
	ASC;
	`

	rows, err := r.pool.Query(ctx, query, restaurantModel.ID)
	if err != nil {
		return domain.Restaurant{}, []domain.Hall{}, fmt.Errorf("query halls: %w", err)
	}
	defer rows.Close()

	hallsDomains := make([]domain.Hall, 0)

	for rows.Next() {
		var hallModel HallModel
		err := rows.Scan(
			&hallModel.ID,
			&hallModel.RestaurantID,
			&hallModel.Name,
			&hallModel.IsActive,
			&hallModel.CreatedAt,
			&hallModel.UpdatedAt,
		)
		if err != nil {
			return domain.Restaurant{}, []domain.Hall{}, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrNotFound)
		}

		hallDomain := domain.NewHall(
			hallModel.ID,
			hallModel.RestaurantID,
			hallModel.Name,
			hallModel.IsActive,
			hallModel.CreatedAt,
			hallModel.UpdatedAt,
		)

		hallsDomains = append(hallsDomains, *hallDomain)
	}

	if err := rows.Err(); err != nil {
		return domain.Restaurant{}, []domain.Hall{}, fmt.Errorf("rosw error: %w", err)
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

	return *restaurantDomain, hallsDomains, nil
}
