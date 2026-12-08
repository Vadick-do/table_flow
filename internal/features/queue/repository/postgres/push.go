package queue_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

func (r *QueueRepository) SavePush(ctx context.Context, token string, sub domain.PushSubscription) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	const query = `
	INSERT INTO table_flow.web_push_subscriptions (queue_entry_id, endpoint, p256dh_key, auth_key)
	SELECT id, $2, $3, $4 FROM table_flow.queue_entries
	WHERE session_token = $1 AND status = 'waiting' AND preferred_channel = 'web' FOR UPDATE
	ON CONFLICT (queue_entry_id, endpoint) DO UPDATE
	SET p256dh_key = EXCLUDED.p256dh_key, auth_key = EXCLUDED.auth_key, created_at = NOW()`

	result, err := r.pool.Exec(ctx, query, token, sub.Endpoint, sub.P256dh, sub.Auth)
	if err != nil {
		return fmt.Errorf("save push subscription: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("waiting ticket not found: %w", core_errors.ErrNotFound)
	}
	return nil
}

func (r *QueueRepository) PushSubscriptions(ctx context.Context, id uuid.UUID) ([]domain.PushSubscription, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	rows, err := r.pool.Query(ctx, `
		SELECT endpoint, p256dh_key, auth_key FROM table_flow.web_push_subscriptions
		WHERE queue_entry_id = $1 ORDER BY created_at DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscriptions []domain.PushSubscription
	for rows.Next() {
		var sub domain.PushSubscription
		if err := rows.Scan(&sub.Endpoint, &sub.P256dh, &sub.Auth); err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, sub)
	}
	return subscriptions, rows.Err()
}

func (r *QueueRepository) DeletePush(ctx context.Context, id uuid.UUID, sub domain.PushSubscription) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	_, err := r.pool.Exec(ctx, `DELETE FROM table_flow.web_push_subscriptions
		WHERE queue_entry_id = $1 AND endpoint = $2 AND p256dh_key = $3 AND auth_key = $4`,
		id, sub.Endpoint, sub.P256dh, sub.Auth)
	return err
}
