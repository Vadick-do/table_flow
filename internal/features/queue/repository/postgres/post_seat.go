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

func (r *QueueRepository) PostSeat(
	ctx context.Context,
	queueEntryID uuid.UUID,
	tableID uuid.UUID,
	queueVersion int,
	tableVersion int,
) (domain.QueueEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	query := `
	UPDATE table_flow.tables
	SET status = 'occupied', version = version + 1, updated_at = NOW()
	WHERE id = $1 AND version = $2 AND status = 'free'
	RETURNING restaurant_id;
	`

	var tableRestaurantID uuid.UUID
	err = tx.QueryRow(ctx, query, tableID, tableVersion).Scan(&tableRestaurantID)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		existsErr := tx.QueryRow(
			ctx,
			`SELECT EXISTS(SELECT 1 FROM table_flow.tables WHERE id = $1);`,
			tableID,
		).Scan(&exists)

		if existsErr != nil {
			return domain.QueueEntry{}, fmt.Errorf("check table exists: %w", existsErr)
		}

		if !exists {
			return domain.QueueEntry{}, fmt.Errorf("table not found: %w", core_errors.ErrNotFound)
		}

		return domain.QueueEntry{}, fmt.Errorf("table status or version conflict: %w", core_errors.ErrConflict)
	}
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("update table status: %w", err)
	}

	query = `
	UPDATE table_flow.queue_entries
	SET
		status = 'seated',
		assigned_table_id = $1,
		seated_at = NOW(),
		completed_at = NOW(),
		version = version + 1,
		updated_at = NOW()
	WHERE id = $2
		AND version = $3
		AND restaurant_id = $4
		AND status IN ('called', 'confirmed', 'delayed')
	RETURNING
		id, restaurant_id, hall_id, ticket_number, session_token,
		guest_name, phone, guest_count, comment, preferred_channel,
		messenger_user_id, messenger_chat_id,
		status, assigned_table_id, delay_minutes, cancellation_reason,
		version, created_at, called_at, confirmed_at, seated_at,
		completed_at, anonymized_at, updated_at;
	`

	var queueEntryModel QueueEntryModel
	err = tx.QueryRow(ctx, query, tableID, queueEntryID, queueVersion, tableRestaurantID).Scan(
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
		existsErr := tx.QueryRow(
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

		return domain.QueueEntry{}, fmt.Errorf("queue entry status, version or restaurant conflict: %w", core_errors.ErrConflict)
	}
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("update queue entry status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.QueueEntry{}, fmt.Errorf("commit tx: %w", err)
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
