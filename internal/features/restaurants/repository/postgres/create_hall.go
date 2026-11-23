package restaurants_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/jackc/pgx/v5/pgconn"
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
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Hall{}, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrConflict)
	}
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
