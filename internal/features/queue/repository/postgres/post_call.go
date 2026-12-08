package queue_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (r *QueueRepository) PostCall(
	ctx context.Context,
	entryID uuid.UUID,
	version int,
	tableID *uuid.UUID,
	tableVersion *int,
) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	WITH entry AS (
		SELECT id, restaurant_id, hall_id, guest_count
		FROM table_flow.queue_entries WHERE id = $1 AND version = $2 AND status = 'waiting'
		FOR UPDATE
	), chosen AS (
		SELECT t.id FROM entry AS q
		JOIN table_flow.tables AS t ON t.restaurant_id = q.restaurant_id
		JOIN table_flow.halls AS h ON h.id = t.hall_id AND h.restaurant_id = t.restaurant_id
		WHERE t.status = 'free' AND h.is_active
			AND (q.hall_id IS NULL OR t.hall_id = q.hall_id)
			AND q.guest_count BETWEEN t.min_seats AND t.max_seats
			AND ($3::uuid IS NULL OR (t.id = $3 AND t.version = $4))
		ORDER BY t.max_seats, t.table_number, t.id
		LIMIT 1 FOR UPDATE OF t SKIP LOCKED
	), held AS (
		UPDATE table_flow.tables AS t SET status = 'reserved', version = t.version + 1, updated_at = NOW()
		FROM chosen WHERE t.id = chosen.id RETURNING t.id
	), called AS (
		UPDATE table_flow.queue_entries AS q
		SET status = 'called', version = q.version + 1, assigned_table_id = held.id,
			called_at = NOW(), hold_until = NOW() + make_interval(mins => restaurant.call_timeout_min), updated_at = NOW()
		FROM entry, held, table_flow.restaurants AS restaurant
		WHERE q.id = entry.id AND restaurant.id = entry.restaurant_id
		RETURNING q.*
	)
	SELECT ` + queueColumns + ` FROM called`

	entry, err := r.changedEntry(ctx, entryID, query, entryID, version, tableID, tableVersion)
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("reserve a compatible free table for the call: %w", err)
	}
	return entry, nil
}
