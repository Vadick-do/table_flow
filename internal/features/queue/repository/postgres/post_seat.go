package queue_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (r *QueueRepository) PostSeat(
	ctx context.Context,
	entryID uuid.UUID,
	tableID uuid.UUID,
	queueVersion int,
	tableVersion int,
) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	WITH entry AS (
		SELECT id, restaurant_id, hall_id, guest_count, assigned_table_id
		FROM table_flow.queue_entries
		WHERE id = $1 AND version = $2 AND status IN ('called', 'confirmed', 'delayed')
			AND hold_until > clock_timestamp()
		FOR UPDATE
	), occupied AS (
		UPDATE table_flow.tables AS t SET status = 'occupied', version = t.version + 1, updated_at = NOW()
		FROM entry AS q
		WHERE t.id = $3 AND t.version = $4 AND t.restaurant_id = q.restaurant_id
			AND (q.hall_id IS NULL OR t.hall_id = q.hall_id)
			AND q.guest_count BETWEEN t.min_seats AND t.max_seats
			AND ((q.assigned_table_id = t.id AND t.status = 'reserved')
				OR (q.assigned_table_id IS NULL AND t.status = 'free'))
		RETURNING t.id
	), seated AS (
		UPDATE table_flow.queue_entries AS q SET status = 'seated', assigned_table_id = occupied.id,
			version = q.version + 1, seated_at = NOW(), completed_at = NOW(), updated_at = NOW(), hold_until = NULL
		FROM entry, occupied WHERE q.id = entry.id RETURNING q.*
	)
	SELECT ` + queueColumns + ` FROM seated`

	entry, err := r.changedEntry(ctx, entryID, query, entryID, queueVersion, tableID, tableVersion)
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("seat party at the held table: %w", err)
	}
	return entry, nil
}
