package tables_postgres_repository

import core_postgres_pool "github.com/Vadick-do/table_flow/internal/core/repository/postgres/pool"

type TablesRepository struct {
	pool core_postgres_pool.Pool
}

func NewTablesRepository(
	pool core_postgres_pool.Pool,
) *TablesRepository {
	return &TablesRepository{
		pool: pool,
	}
}
