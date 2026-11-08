package domain

import (
	"fmt"
	"strings"
	"time"

	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

type Hall struct {
	ID           uuid.UUID
	RestaurantID uuid.UUID
	Name         string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewHallUnitialized(
	restaurantID uuid.UUID,
	name string,
) *Hall {
	now := time.Now().UTC()

	return &Hall{
		ID:           uuid.New(),
		RestaurantID: restaurantID,
		Name:         name,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func NewHall(
	id uuid.UUID,
	restaurantID uuid.UUID,
	name string,
	isActive bool,
	createdAt time.Time,
	updatedAt time.Time,
) *Hall {
	return &Hall{
		ID:           id,
		RestaurantID: restaurantID,
		Name:         name,
		IsActive:     isActive,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
	}
}

func (h *Hall) Validate() error {
	if h.ID == uuid.Nil {
		return fmt.Errorf("hall id is required: %w", core_errors.ErrInvalidArgument)
	}

	if h.RestaurantID == uuid.Nil {
		return fmt.Errorf("restaurant id is required: %w", core_errors.ErrInvalidArgument)
	}

	name := strings.TrimSpace(h.Name)
	if len(name) < 2 || len(name) > 100 {
		return fmt.Errorf("hall name must be between 2 and 100 characters: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
