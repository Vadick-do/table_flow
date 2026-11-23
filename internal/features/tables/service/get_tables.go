package tables_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

func (s *TablesService) GetTables(
	ctx context.Context,
	restaurantID uuid.UUID,
	hallID *uuid.UUID,
	tableStatus *string,
) ([]domain.Table, error) {
	var status *domain.TableStatus
	if tableStatus != nil {
		parsed := domain.TableStatus(*tableStatus)
		if !parsed.IsValid() {
			return nil, fmt.Errorf("invalid table status %q: %w", *tableStatus, core_errors.ErrInvalidArgument)
		}
		status = &parsed
	}

	tables, err := s.tablesRepository.GetTables(ctx, restaurantID, hallID, status)
	if err != nil {
		return []domain.Table{}, fmt.Errorf("get tables: %w", err)
	}

	return tables, nil
}
