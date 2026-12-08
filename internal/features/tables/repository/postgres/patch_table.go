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

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Table{}, fmt.Errorf("begin table update: %w", err)
	}
	defer tx.Rollback(ctx)

	var currentVersion int
	err = tx.QueryRow(ctx, `SELECT version FROM table_flow.tables WHERE id = $1 FOR UPDATE`, tableID).Scan(&currentVersion)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Table{}, core_errors.ErrNotFound
	}
	if err != nil {
		return domain.Table{}, fmt.Errorf("lock table: %w", err)
	}
	if currentVersion != version {
		return domain.Table{}, fmt.Errorf("table version conflict: %w", core_errors.ErrConflict)
	}

	query := `
	UPDATE table_flow.tables
	SET status = $1, version = version + 1, updated_at = NOW()
	WHERE id = $2 AND NOT EXISTS (
		SELECT 1 FROM table_flow.queue_entries WHERE assigned_table_id = $2
			AND status IN ('called', 'confirmed', 'delayed')
	)
	RETURNING id, restaurant_id, hall_id, table_number, min_seats, max_seats, status, version, created_at, updated_at;
	`

	row := tx.QueryRow(ctx, query, status, tableID)

	var tableModel TableModel
	err = row.Scan(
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
		return domain.Table{}, fmt.Errorf("table is held for a ticket: %w", core_errors.ErrConflict)
	}
	if err != nil {
		return domain.Table{}, fmt.Errorf("scan error: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Table{}, fmt.Errorf("commit table update: %w", err)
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
