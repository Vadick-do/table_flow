package queue_postgres_repository

import "github.com/Vadick-do/table_flow/internal/core/domain"

const queueColumns = `id, restaurant_id, hall_id, ticket_number, session_token,
	guest_name, phone, guest_count, comment, preferred_channel, messenger_user_id, messenger_chat_id,
	status, assigned_table_id, delay_minutes, cancellation_reason, version,
	created_at, called_at, hold_until, confirmed_at, seated_at, completed_at, anonymized_at, updated_at`

func scanQueueEntry(row interface{ Scan(...any) error }) (domain.QueueEntry, error) {
	var entry domain.QueueEntry
	var guestName *string
	err := row.Scan(
		&entry.ID, &entry.RestaurantID, &entry.HallID, &entry.TicketNumber, &entry.SessionToken,
		&guestName, &entry.Phone, &entry.GuestCount, &entry.Comment, &entry.PreferredChannel,
		&entry.MessengerUserID, &entry.MessengerChatID, &entry.Status, &entry.AssignedTableID,
		&entry.DelayMinutes, &entry.CancellationReason, &entry.Version, &entry.CreatedAt,
		&entry.CalledAt, &entry.HoldUntil, &entry.ConfirmedAt, &entry.SeatedAt,
		&entry.CompletedAt, &entry.AnonymizedAt, &entry.UpdatedAt,
	)
	if guestName != nil {
		entry.GuestName = *guestName
	}
	return entry, err
}
