package restaurants_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func (r *RestaurantsRepository) CreateHall(
	ctx context.Context,
	hall domain.Hall,
) (domain.Hall, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO table_flow.halls (id, restaurant_id, name, is_active, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, restaurant_id, name, is_active, created_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query,
		hall.ID,
		hall.RestaurantID,
		hall.Name,
		hall.IsActive,
		hall.CreatedAt,
		hall.UpdatedAt)

	var hallModel HallModel
	err := row.Scan(
		&hallModel.ID,
		&hallModel.RestaurantID,
		&hallModel.Name,
		&hallModel.IsActive,
		&hallModel.CreatedAt,
		&hallModel.UpdatedAt,
	)
	if err != nil {
		return domain.Hall{}, fmt.Errorf("scan error: %w", err)
	}

	hallDomain := domain.NewHall(
		hallModel.ID,
		hallModel.RestaurantID,
		hallModel.Name,
		hallModel.IsActive,
		hallModel.CreatedAt,
		hallModel.UpdatedAt,
	)

	return *hallDomain, nil
}
