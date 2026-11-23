package tables_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func (s *TablesService) CreateTable(
	ctx context.Context,
	table domain.Table,
) (domain.Table, error) {
	if err := table.Validate(); err != nil {
		return domain.Table{}, fmt.Errorf("validate table domain: %w", err)
	}

	table, err := s.tablesRepository.CreateTable(ctx, table)
	if err != nil {
		return domain.Table{}, fmt.Errorf("create table: %w", err)
	}

	return table, nil
}
