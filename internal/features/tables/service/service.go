package tables_service

import (
	"context"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

type TablesService struct {
	tablesRepository TablesRepository
}

type TablesRepository interface {
	CreateTable(
		ctx context.Context,
		table domain.Table,
	) (domain.Table, error)
	GetTables(
		ctx context.Context,
		restaurantID uuid.UUID,
		hallID *uuid.UUID,
		tableStatus *domain.TableStatus,
	) ([]domain.Table, error)
	PatchTable(
		ctx context.Context,
		tableID uuid.UUID,
		status domain.TableStatus,
		version int,
	) (domain.Table, error)
}

func NewTableService(
	tablesRepository TablesRepository,
) *TablesService {
	return &TablesService{
		tablesRepository: tablesRepository,
	}
}
