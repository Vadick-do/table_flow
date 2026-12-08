package queue_postgres_repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	core_postgres_pool "github.com/Vadick-do/table_flow/internal/core/repository/postgres/pool"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type QueueRepository struct {
	pool core_postgres_pool.Pool
}

func NewQueueRepository(
	pool core_postgres_pool.Pool,
) *QueueRepository {
	return &QueueRepository{
		pool: pool,
	}
}

func (r *QueueRepository) changedEntry(ctx context.Context, id uuid.UUID, query string, args ...any) (domain.QueueEntry, error) {
	entry, err := scanQueueEntry(r.pool.QueryRow(ctx, query, args...))
	if !errors.Is(err, pgx.ErrNoRows) {
		return entry, err
	}

	var exists bool
	err = r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM table_flow.queue_entries WHERE id = $1)`, id).Scan(&exists)
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("check queue entry exists: %w", err)
	}
	if !exists {
		return domain.QueueEntry{}, core_errors.ErrNotFound
	}
	return domain.QueueEntry{}, core_errors.ErrConflict
}
