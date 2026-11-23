package tables_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *TablesRepository) CreateTable(
	ctx context.Context,
	table domain.Table,
) (domain.Table, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO table_flow.tables (id, restaurant_id, hall_id, table_number, min_seats, max_seats, status, version, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	RETURNING id, restaurant_id, hall_id, table_number, min_seats, max_seats, status, version, created_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query,
		table.ID,
		table.RestaurantID,
		table.HallID,
		table.TableNumber,
		table.MinSeats,
		table.MaxSeats,
		table.Status,
		table.Version,
		table.CreatedAt,
		table.UpdatedAt,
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
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Table{}, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrConflict)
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
