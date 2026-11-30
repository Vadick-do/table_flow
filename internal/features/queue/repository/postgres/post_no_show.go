package queue_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *QueueRepository) PostNoShow(
	ctx context.Context,
	queueEntryID uuid.UUID,
	version int,
) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE table_flow.queue_entries
	SET status = 'no_show', version = version + 1, completed_at = NOW(), updated_at = NOW()
	WHERE id = $1 AND version = $2 AND status IN ('called', 'confirmed', 'delayed')
	RETURNING
	id, restaurant_id, hall_id, ticket_number, session_token,
    guest_name, phone, guest_count, comment, preferred_channel,
    messenger_user_id, messenger_chat_id,
    status, assigned_table_id, delay_minutes, cancellation_reason,
    version, created_at, called_at, confirmed_at, seated_at,
    completed_at, anonymized_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query, queueEntryID, version)

	var queueEntryModel QueueEntryModel
	err := row.Scan(
		&queueEntryModel.ID,
		&queueEntryModel.RestaurantID,
		&queueEntryModel.HallID,
		&queueEntryModel.TicketNumber,
		&queueEntryModel.SessionToken,
		&queueEntryModel.GuestName,
		&queueEntryModel.Phone,
		&queueEntryModel.GuestCount,
		&queueEntryModel.Comment,
		&queueEntryModel.PreferredChannel,
		&queueEntryModel.MessengerUserID,
		&queueEntryModel.MessengerChatID,
		&queueEntryModel.Status,
		&queueEntryModel.AssignedTableID,
		&queueEntryModel.DelayMinutes,
		&queueEntryModel.CancellationReason,
		&queueEntryModel.Version,
		&queueEntryModel.CreatedAt,
		&queueEntryModel.CalledAt,
		&queueEntryModel.ConfirmedAt,
		&queueEntryModel.SeatedAt,
		&queueEntryModel.CompletedAt,
		&queueEntryModel.AnonymizedAt,
		&queueEntryModel.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		existsErr := r.pool.QueryRow(
			ctx,
			`SELECT EXISTS(SELECT 1 FROM table_flow.queue_entries WHERE id = $1);`,
			queueEntryID,
		).Scan(&exists)
		if existsErr != nil {
			return domain.QueueEntry{}, fmt.Errorf("check queue entry exists: %w", existsErr)
		}
		if !exists {
			return domain.QueueEntry{}, fmt.Errorf("queue entry not found: %w", core_errors.ErrNotFound)
		}

		return domain.QueueEntry{}, fmt.Errorf("queue entry status or version conflict: %w", core_errors.ErrConflict)
	}
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("scan error: %w", err)
	}

	queueEntryDomain := domain.NewQueueEntry(
		queueEntryModel.ID,
		queueEntryModel.RestaurantID,
		queueEntryModel.HallID,
		queueEntryModel.TicketNumber,
		queueEntryModel.SessionToken,
		queueEntryModel.GuestName,
		queueEntryModel.Phone,
		queueEntryModel.GuestCount,
		queueEntryModel.Comment,
		queueEntryModel.PreferredChannel,
		queueEntryModel.MessengerUserID,
		queueEntryModel.MessengerChatID,
		queueEntryModel.Status,
		queueEntryModel.AssignedTableID,
		queueEntryModel.DelayMinutes,
		queueEntryModel.CancellationReason,
		queueEntryModel.Version,
		queueEntryModel.CreatedAt,
		queueEntryModel.CalledAt,
		queueEntryModel.ConfirmedAt,
		queueEntryModel.SeatedAt,
		queueEntryModel.CompletedAt,
		queueEntryModel.AnonymizedAt,
		queueEntryModel.UpdatedAt,
	)

	return *queueEntryDomain, nil
}
