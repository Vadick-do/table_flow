package queue_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *QueueRepository) GetQueueStatus(
	ctx context.Context,
	token *string,
) (domain.QueueEntry, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT ` + queueColumns + `
	FROM table_flow.queue_entries
	WHERE session_token = $1;
	`

	row := r.pool.QueryRow(ctx, query, token)

	entry, err := scanQueueEntry(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.QueueEntry{}, 0, fmt.Errorf("queue entry not found: %w", core_errors.ErrNotFound)
	}
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan queue entry: %w", err)
	}

	if entry.Status != domain.QueueStatusWaiting {
		return entry, 0, nil
	}

	query = `
	SELECT COUNT(*)
	FROM table_flow.queue_entries
	WHERE restaurant_id = $1
  	AND status = 'waiting'
  	AND created_at <= $2;
	`

	var position int
	err = r.pool.QueryRow(ctx, query, entry.RestaurantID, entry.CreatedAt).Scan(&position)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan position: %w", err)
	}

	return entry, position, nil
}
