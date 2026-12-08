package queue_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *QueueRepository) JoinQueue(
	ctx context.Context,
	queueEntry domain.QueueEntry,
) (domain.QueueEntry, int, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Serialize daily ticket number allocation for this restaurant.
	var isQueueOpen bool
	err = tx.QueryRow(
		ctx,
		`SELECT is_queue_open FROM table_flow.restaurants WHERE id = $1 FOR NO KEY UPDATE;`,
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

	queueEntry.CreatedAt = time.Now().UTC()
	queueEntry.UpdatedAt = queueEntry.CreatedAt
	var number int64
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(MAX(substring(ticket_number FROM '^A-([0-9]+)$')::bigint), 0) + 1
		FROM table_flow.queue_entries
		WHERE restaurant_id = $1
		  AND created_at >= date_trunc('day', $2::timestamptz)
		  AND created_at < date_trunc('day', $2::timestamptz) + INTERVAL '1 day';
	`, queueEntry.RestaurantID, queueEntry.CreatedAt).Scan(&number)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("allocate ticket number: %w", err)
	}
	queueEntry.TicketNumber = fmt.Sprintf("A-%02d", number)
	if err := queueEntry.Validate(); err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("validate queue entry: %w", err)
	}

	var fits bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM table_flow.tables AS t
			JOIN table_flow.halls AS h ON h.id = t.hall_id AND h.restaurant_id = t.restaurant_id
			WHERE t.restaurant_id = $1 AND h.is_active
			  AND ($2::uuid IS NULL OR t.hall_id = $2)
			  AND $3 BETWEEN t.min_seats AND t.max_seats
		);
	`, queueEntry.RestaurantID, queueEntry.HallID, queueEntry.GuestCount).Scan(&fits)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("check suitable table: %w", err)
	}
	if !fits {
		return domain.QueueEntry{}, 0, fmt.Errorf("no table fits the party in the requested hall: %w", core_errors.ErrConflict)
	}

	query := `
	INSERT INTO table_flow.queue_entries (
    id, restaurant_id, hall_id, ticket_number, session_token,
    guest_name, phone, guest_count, comment, preferred_channel,
    status, version, created_at, updated_at
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	RETURNING ` + queueColumns

	row := tx.QueryRow(ctx, query,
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

	queueEntry, err = scanQueueEntry(row)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan error: %v: %w", err, core_errors.ErrConflict)
	}
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan error: %w", err)
	}

	query = `
	SELECT COUNT(*)
	FROM table_flow.queue_entries
	WHERE restaurant_id = $1
  	AND status = 'waiting'
  	AND created_at <= $2;
	`

	var position int
	err = tx.QueryRow(ctx, query, queueEntry.RestaurantID, queueEntry.CreatedAt).Scan(&position)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("scan position: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("commit tx: %w", err)
	}

	return queueEntry, position, nil
}
