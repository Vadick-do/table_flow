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
	SELECT
    id, restaurant_id, hall_id, ticket_number, session_token,
    guest_name, phone, guest_count, comment, preferred_channel,
    messenger_user_id, messenger_chat_id,
    status, assigned_table_id, delay_minutes, cancellation_reason,
    version, created_at, called_at, confirmed_at, seated_at,
    completed_at, anonymized_at, updated_at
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
		var queueEntryModel QueueEntryModel
		err := rows.Scan(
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
			return []domain.QueueEntry{}, fmt.Errorf("scan error: %w", err)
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

		queueEntriesDomains = append(queueEntriesDomains, *queueEntryDomain)
	}
	if err := rows.Err(); err != nil {
		return []domain.QueueEntry{}, fmt.Errorf("rows error: %w", err)
	}

	return queueEntriesDomains, nil
}
