package queue_postgres_repository

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
)

func (r *QueueRepository) GetQueueStatus(
	ctx context.Context,
	token *string,
) (domain.QueueEntry, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT 
    id, restaurant_id, hall_id, ticket_number, session_token,
    guest_name, phone, guest_count, comment, preferred_channel,
    messenger_user_id, messenger_chat_id,
    status, assigned_table_id, delay_minutes, cancellation_reason,
    version, created_at, called_at, confirmed_at, seated_at,
    completed_at, anonymized_at, updated_at
	FROM table_flow.queue_entries
	WHERE session_token = $1;
	`

	row := r.pool.QueryRow(ctx, query, token)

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
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrNotFound)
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

	query = `
	SELECT COUNT(*)
	FROM table_flow.queue_entries
	WHERE restaurant_id = $1
  	AND status = 'waiting'
  	AND created_at <= $2;
	`

	var position int
	err = r.pool.QueryRow(ctx, query, queueEntryDomain.RestaurantID, queueEntryDomain.CreatedAt).Scan(&position)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan position: %w", err)
	}

	return *queueEntryDomain, position, nil
}
