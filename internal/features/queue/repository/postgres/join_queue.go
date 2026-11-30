package queue_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *QueueRepository) JoinQueue(
	ctx context.Context,
	queueEntry domain.QueueEntry,
) (domain.QueueEntry, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	var isQueueOpen bool
	err := r.pool.QueryRow(
		ctx,
		`SELECT is_queue_open FROM table_flow.restaurants WHERE id = $1;`,
		queueEntry.RestaurantID,
	).Scan(&isQueueOpen)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.QueueEntry{}, 0, fmt.Errorf("restaurant not found: %w", core_errors.ErrNotFound)
	}
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("check restaurant queue open: %w", err)
	}
	if !isQueueOpen {
		return domain.QueueEntry{}, 0, fmt.Errorf("restaurant queue is closed: %w", core_errors.ErrConflict)
	}

	query := `
	INSERT INTO table_flow.queue_entries (
    id, restaurant_id, hall_id, ticket_number, session_token,
    guest_name, phone, guest_count, comment, preferred_channel,
    status, version, created_at, updated_at
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	RETURNING 
    id, restaurant_id, hall_id, ticket_number, session_token,
    guest_name, phone, guest_count, comment, preferred_channel,
	messenger_user_id, messenger_chat_id,
    status, assigned_table_id, delay_minutes, cancellation_reason,
    version, created_at, called_at, confirmed_at, seated_at,
    completed_at, anonymized_at, updated_at;
	`

	row := r.pool.QueryRow(ctx, query,
		queueEntry.ID,
		queueEntry.RestaurantID,
		queueEntry.HallID,
		queueEntry.TicketNumber,
		queueEntry.SessionToken,
		queueEntry.GuestName,
		queueEntry.Phone,
		queueEntry.GuestCount,
		queueEntry.Comment,
		queueEntry.PreferredChannel,
		queueEntry.Status,
		queueEntry.Version,
		queueEntry.CreatedAt,
		queueEntry.UpdatedAt,
	)

	var queueEntryModel QueueEntryModel
	err = row.Scan(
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
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrConflict)
	}
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan error: %w", err)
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

func (r *QueueRepository) CountTodayEntries(
	ctx context.Context,
	restaurantID uuid.UUID,
) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT COUNT(*)
	FROM table_flow.queue_entries
	WHERE restaurant_id=$1 AND created_at >= CURRENT_DATE;
	`

	var count int
	err := r.pool.QueryRow(ctx, query, restaurantID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("scan count today entries: %w", err)
	}

	return count, nil
}
