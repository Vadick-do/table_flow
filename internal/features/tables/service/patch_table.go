package tables_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

func (s *TablesService) PatchTable(
	ctx context.Context,
	tableID uuid.UUID,
	status string,
	version int,
) (domain.Table, error) {
	tableStatus := domain.TableStatus(status)
	if !tableStatus.IsValid() {
		return domain.Table{}, fmt.Errorf("invalid table status %q: %w", status, core_errors.ErrInvalidArgument)
	}

	table, err := s.tablesRepository.PatchTable(ctx, tableID, tableStatus, version)
	if err != nil {
		return domain.Table{}, fmt.Errorf("patch table: %w", err)
	}

	return table, nil
}
