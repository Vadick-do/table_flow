package tables_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (r *TablesRepository) GetTables(
	ctx context.Context,
	restaurantID uuid.UUID,
	hallID *uuid.UUID,
	tableStatus *domain.TableStatus,
) ([]domain.Table, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, restaurant_id, hall_id, table_number, min_seats, max_seats, status, version, created_at, updated_at,
		EXISTS (SELECT 1 FROM table_flow.queue_entries q WHERE q.assigned_table_id = t.id
			AND q.status IN ('called', 'confirmed', 'delayed'))
	FROM table_flow.tables AS t
	WHERE restaurant_id = $1
  	AND ($2::uuid IS NULL OR hall_id = $2)
  	AND ($3::text IS NULL OR status = $3::text::table_flow.table_status)
	ORDER BY table_number ASC;
	`

	var statusParam *string
	if tableStatus != nil {
		s := string(*tableStatus)
		statusParam = &s
	}

	rows, err := r.pool.Query(ctx, query, restaurantID, hallID, statusParam)
	if err != nil {
		return []domain.Table{}, fmt.Errorf("query tables: %w", err)
	}
	defer rows.Close()

	tablesDomains := make([]domain.Table, 0)
	for rows.Next() {
		var tableModel TableModel
		var held bool
		err := rows.Scan(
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
			&held,
		)
		if err != nil {
			return []domain.Table{}, fmt.Errorf("scan error: %w", err)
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

		tableDomain.IsHeld = held
		tablesDomains = append(tablesDomains, *tableDomain)
	}

	if err := rows.Err(); err != nil {
		return []domain.Table{}, fmt.Errorf("rows error: %w", err)
	}

	return tablesDomains, nil
}
