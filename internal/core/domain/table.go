package domain

import (
	"fmt"
	"strings"
	"time"

	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

type Table struct {
	ID           uuid.UUID
	RestaurantID uuid.UUID
	HallID       uuid.UUID
	TableNumber  string
	MinSeats     int
	MaxSeats     int
	Status       TableStatus
	IsHeld       bool
	Version      int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewTableUnitialized(
	restaurantID uuid.UUID,
	hallID uuid.UUID,
	tableNumber string,
	maxSeats int,
	minSeats int,
) *Table {
	now := time.Now().UTC()

	if minSeats <= 0 {
		minSeats = 1
	}

	return &Table{
		ID:           uuid.New(),
		RestaurantID: restaurantID,
		HallID:       hallID,
		TableNumber:  tableNumber,
		MinSeats:     minSeats,
		MaxSeats:     maxSeats,
		Status:       TableStatusFree,
		Version:      1,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func NewTable(
	id uuid.UUID,
	restaurantID uuid.UUID,
	hallID uuid.UUID,
	tableNumber string,
	minSeats int,
	maxSeats int,
	status TableStatus,
	version int,
	createdAt time.Time,
	updatedAt time.Time,
) *Table {
	if minSeats <= 0 {
		minSeats = 1
	}

	return &Table{
		ID:           id,
		RestaurantID: restaurantID,
		HallID:       hallID,
		TableNumber:  tableNumber,
		MinSeats:     minSeats,
		MaxSeats:     maxSeats,
		Status:       status,
		Version:      version,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}

func (t *Table) Validate() error {
	if t.ID == uuid.Nil {
		return fmt.Errorf("table id is required: %w", core_errors.ErrInvalidArgument)
	}

	if t.RestaurantID == uuid.Nil {
		return fmt.Errorf("restaurant id is required: %w", core_errors.ErrInvalidArgument)
	}

	if t.HallID == uuid.Nil {
		return fmt.Errorf("hall id is required: %w", core_errors.ErrInvalidArgument)
	}

	tableNumber := strings.TrimSpace(t.TableNumber)
	if len(tableNumber) < 1 || len(tableNumber) > 32 {
		return fmt.Errorf("table number must be between 1 and 32 characters: %w", core_errors.ErrInvalidArgument)
	}

	if t.MinSeats < 1 {
		return fmt.Errorf("min seats must be 1: %w", core_errors.ErrInvalidArgument)
	}

	if t.MaxSeats < t.MinSeats {
		return fmt.Errorf("max seats must be >= min seats: %w", core_errors.ErrInvalidArgument)
	}

	if t.MaxSeats < 1 || t.MaxSeats > 50 {
		return fmt.Errorf("max seats must be between 1 and 50 characters: %w", core_errors.ErrInvalidArgument)
	}

	switch t.Status {
	case TableStatusCleaning, TableStatusFree, TableStatusOccupied, TableStatusReserved:
	default:
		return fmt.Errorf("invalid table status: %w", core_errors.ErrInvalidArgument)
	}

	if t.Version < 1 {
		return fmt.Errorf("version must be greater than or equal to 1: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
