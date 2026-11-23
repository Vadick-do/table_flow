package tables_postgres_repository

import (
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

type TableModel struct {
	ID           uuid.UUID
	RestaurantID uuid.UUID
	HallID       uuid.UUID
	TableNumber  string
	MinSeats     int
	MaxSeats     int
	Status       domain.TableStatus
	Version      int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
