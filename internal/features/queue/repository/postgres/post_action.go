package queue_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (r *QueueRepository) PostAction(ctx context.Context, entry domain.QueueEntry) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	if entry.Status == domain.QueueStatusCancelled {
		return r.changedEntry(ctx, entry.ID,
			finishedQueue(`id = $3 AND version = $4 AND `+cancellable),
			entry.Status, entry.CancellationReason, entry.ID, entry.Version)
	}

	const query = `
	UPDATE table_flow.queue_entries SET status = $1, confirmed_at = $2, version = version + 1, updated_at = NOW()
	WHERE id = $3 AND version = $4 AND hold_until > clock_timestamp()
	RETURNING ` + queueColumns

	return r.changedEntry(ctx, entry.ID, query, entry.Status, entry.ConfirmedAt, entry.ID, entry.Version)
}

func (r *QueueRepository) ExtendHold(ctx context.Context, id uuid.UUID, version int) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	WITH extended AS (
		UPDATE table_flow.queue_entries AS q
		SET hold_until = q.hold_until + make_interval(mins => restaurant.call_timeout_min),
			delay_minutes = q.delay_minutes + restaurant.call_timeout_min, version = q.version + 1, updated_at = NOW()
		FROM table_flow.restaurants AS restaurant
		WHERE q.id = $1 AND q.version = $2 AND q.status IN ('called', 'confirmed', 'delayed')
			AND q.assigned_table_id IS NOT NULL AND q.hold_until > clock_timestamp() AND restaurant.id = q.restaurant_id
		RETURNING q.*
	)
	SELECT ` + queueColumns + ` FROM extended`

	entry, err := r.changedEntry(ctx, id, query, id, version)
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("extend active table hold: %w", err)
	}
	return entry, nil
}
