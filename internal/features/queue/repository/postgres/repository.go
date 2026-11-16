package queue_postgres_repository

import core_postgres_pool "github.com/Vadick-do/table_flow/internal/core/repository/postgres/pool"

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
