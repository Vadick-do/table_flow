package tables_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *TablesRepository) PatchTable(
	ctx context.Context,
	tableID uuid.UUID,
	status domain.TableStatus,
	version int,
) (domain.Table, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE table_flow.tables
	SET status = $1, version = version + 1, updated_at = NOW()
	WHERE id = $2 AND version = $3
	RETURNING id, restaurant_id, hall_id, table_number, min_seats, max_seats, status, version, created_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query,
		status,
		tableID,
		version,
	)

	var tableModel TableModel
	err := row.Scan(
		&tableModel.ID,
		&tableModel.RestaurantID,
		&tableModel.HallID,
		&tableModel.TableNumber,
		&tableModel.MinSeats,
		&tableModel.MaxSeats,
		&tableModel.Status,
		&tableModel.Version,
		&tableModel.CreatedAt,
		&tableModel.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		existsErr := r.pool.QueryRow(
			ctx,
			`SELECT EXISTS(SELECT 1 FROM table_flow.tables WHERE id = $1);`,
			tableID,
		).Scan(&exists)
		if existsErr != nil {
			return domain.Table{}, fmt.Errorf("check table exists: %w", existsErr)
		}
		if !exists {
			return domain.Table{}, fmt.Errorf("table not found: %w", core_errors.ErrNotFound)
		}

		return domain.Table{}, fmt.Errorf("table version conflict: %w", core_errors.ErrConflict)
	}
	if err != nil {
		return domain.Table{}, fmt.Errorf("scan error: %w", err)
	}

	tableDomain := domain.NewTable(
		tableModel.ID,
		tableModel.RestaurantID,
		tableModel.HallID,
		tableModel.TableNumber,
		tableModel.MinSeats,
		tableModel.MaxSeats,
		tableModel.Status,
		tableModel.Version,
		tableModel.CreatedAt,
		tableModel.UpdatedAt,
	)

	return *tableDomain, nil
}
