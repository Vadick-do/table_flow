package queue_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (r *QueueRepository) GetHostess(
	ctx context.Context,
	restaurantID uuid.UUID,
	hallID *uuid.UUID,
	queueStatus *domain.QueueStatus,
) ([]domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT ` + queueColumns + `
	FROM table_flow.queue_entries
	WHERE restaurant_id = $1
  	AND ($2::uuid IS NULL OR hall_id = $2)
  	AND (
    	($3::text IS NULL AND status IN ('waiting', 'called', 'confirmed', 'delayed'))
    	OR status = $3::text::table_flow.queue_status
  	)
	ORDER BY created_at ASC;
	`

	var statusParam *string
	if queueStatus != nil {
		s := string(*queueStatus)
		statusParam = &s
	}

	rows, err := r.pool.Query(ctx, query, restaurantID, hallID, statusParam)
	if err != nil {
		return []domain.QueueEntry{}, fmt.Errorf("query hostess: %w", err)
	}
	defer rows.Close()

	queueEntriesDomains := make([]domain.QueueEntry, 0)

	for rows.Next() {
		entry, err := scanQueueEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan queue entry: %w", err)
		}
		queueEntriesDomains = append(queueEntriesDomains, entry)
	}
	if err := rows.Err(); err != nil {
		return []domain.QueueEntry{}, fmt.Errorf("rows error: %w", err)
	}

	return queueEntriesDomains, nil
}
