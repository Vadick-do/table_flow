package tables_transport_http

import (
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

type TableDTOResponse struct {
	ID           uuid.UUID          `json:"id"`
	RestaurantID uuid.UUID          `json:"restaurant_id"`
	HallID       uuid.UUID          `json:"hall_id"`
	TableNumber  string             `json:"table_number"`
	MinSeats     int                `json:"min_seats"`
	MaxSeats     int                `json:"max_seats"`
	Status       domain.TableStatus `json:"status"`
	IsHeld       bool               `json:"is_held"`
	Version      int                `json:"version"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

type TablesDTOResponse struct {
	Tables []TableDTOResponse `json:"tables"`
}

func tableDTOFromDomain(table domain.Table) TableDTOResponse {
	return TableDTOResponse{
		ID:           table.ID,
		RestaurantID: table.RestaurantID,
		HallID:       table.HallID,
		TableNumber:  table.TableNumber,
		MinSeats:     table.MinSeats,
		MaxSeats:     table.MaxSeats,
		Status:       table.Status,
		IsHeld:       table.IsHeld,
		Version:      table.Version,
		CreatedAt:    table.CreatedAt,
		UpdatedAt:    table.UpdatedAt,
	}
}

func tableDomainFromDTO(dto CreateTableRequest) domain.Table {
	minSeats := 1
	if dto.MinSeats != nil {
		minSeats = *dto.MinSeats
	}

	return *domain.NewTableUnitialized(
		dto.RestaurantID,
		dto.HallID,
		dto.TableNumber,
		dto.MaxSeats,
		minSeats,
	)
}

func tablesDTOFromDomains(tables []domain.Table) TablesDTOResponse {
	tablesDTO := make([]TableDTOResponse, 0, len(tables))
	for i := range tables {
		tablesDTO = append(tablesDTO, tableDTOFromDomain(tables[i]))
	}

	return TablesDTOResponse{
		Tables: tablesDTO,
	}
}
