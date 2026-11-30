package queue_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/jackc/pgx/v5"
)

func (r *QueueRepository) PostAction(
	ctx context.Context,
	queueEntry domain.QueueEntry,
) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE table_flow.queue_entries
	SET status = $1, cancellation_reason = $2, confirmed_at = $3, completed_at = $4, version = version + 1, updated_at = NOW()
	WHERE session_token = $5 AND version = $6
	RETURNING 
	id, restaurant_id, hall_id, ticket_number, session_token,
    guest_name, phone, guest_count, comment, preferred_channel,
    messenger_user_id, messenger_chat_id,
    status, assigned_table_id, delay_minutes, cancellation_reason,
    version, created_at, called_at, confirmed_at, seated_at,
    completed_at, anonymized_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query,
		queueEntry.Status,
		queueEntry.CancellationReason,
		queueEntry.ConfirmedAt,
		queueEntry.CompletedAt,
		queueEntry.SessionToken,
		queueEntry.Version,
	)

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
		return domain.QueueEntry{}, fmt.Errorf("queue entry version conflict: %w", core_errors.ErrConflict)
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
