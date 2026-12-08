package queue_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

const (
	activeCall  = `status IN ('called', 'confirmed', 'delayed')`
	cancellable = `(status = 'waiting' OR (` + activeCall + ` AND hold_until > clock_timestamp()))`
)

// A terminal transition and the release of its table commit together.
func finishedQueue(condition string) string {
	return `
	WITH finished AS (
		UPDATE table_flow.queue_entries SET status = $1, cancellation_reason = $2, hold_until = NULL,
			version = version + 1, completed_at = NOW(), updated_at = NOW()
		WHERE ` + condition + ` RETURNING *
	), released AS (
		UPDATE table_flow.tables AS t SET status = 'free', version = t.version + 1, updated_at = NOW()
		FROM finished AS q WHERE t.id = q.assigned_table_id AND t.status = 'reserved'
	)
	SELECT ` + queueColumns + ` FROM finished`
}

func (r *QueueRepository) PostNoShow(ctx context.Context, id uuid.UUID, version int) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	return r.changedEntry(ctx, id, finishedQueue(`id = $3 AND version = $4 AND `+activeCall),
		domain.QueueStatusNoShow, nil, id, version)
}

func (r *QueueRepository) Cancel(ctx context.Context, id uuid.UUID, version int) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	return r.changedEntry(ctx, id, finishedQueue(`id = $3 AND version = $4 AND `+cancellable),
		domain.QueueStatusCancelled, nil, id, version)
}

func (r *QueueRepository) ExpireHolds(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	_, err := r.pool.Exec(ctx, finishedQueue(`id IN (
		SELECT id FROM table_flow.queue_entries WHERE `+activeCall+` AND hold_until <= statement_timestamp()
		ORDER BY hold_until LIMIT 100 FOR UPDATE SKIP LOCKED
	)`), domain.QueueStatusNoShow, nil)
	if err != nil {
		return fmt.Errorf("expire table holds: %w", err)
	}
	return nil
}
