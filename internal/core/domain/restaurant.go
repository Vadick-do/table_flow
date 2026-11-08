package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

const (
	DefaultAvgDiningDurationMin = 45
	DefaultCallTimeoutMin       = 10
)

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Restaurant struct {
	ID                   uuid.UUID
	Name                 string
	Slug                 string
	IsQueueOpen          bool
	AvgDiningDurationMin int
	CallTimeoutMin       int
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func NewRestaurantUnitialized(
	name string,
	slug string,
	avgDiningDurationMin int,
	callTimeoutMin int,
) *Restaurant {
	if avgDiningDurationMin <= 0 {
		avgDiningDurationMin = DefaultAvgDiningDurationMin
	}

	if callTimeoutMin <= 0 {
		callTimeoutMin = DefaultCallTimeoutMin
	}

	now := time.Now().UTC()

	return &Restaurant{
		ID:                   uuid.New(),
		Name:                 name,
		Slug:                 slug,
		IsQueueOpen:          true,
		AvgDiningDurationMin: avgDiningDurationMin,
		CallTimeoutMin:       callTimeoutMin,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}

func NewRestaurant(
	id uuid.UUID,
	name string,
	slug string,
	isQueueOpen bool,
	avgDiningDurationMin int,
	callTimeoutMin int,
	createdAt time.Time,
	updatedAt time.Time,
) *Restaurant {
	return &Restaurant{
		ID:                   id,
		Name:                 name,
		Slug:                 slug,
		IsQueueOpen:          isQueueOpen,
		AvgDiningDurationMin: avgDiningDurationMin,
		CallTimeoutMin:       callTimeoutMin,
		CreatedAt:            createdAt,
		UpdatedAt:            updatedAt,
	}
}

func (r *Restaurant) Validate() error {
	if r.ID == uuid.Nil {
		return fmt.Errorf("restaurant id is required: %w", core_errors.ErrInvalidArgument)
	}

	name := strings.TrimSpace(r.Name)
	if len(name) < 2 || len(name) > 255 {
		return fmt.Errorf("restaurant name must be between 2 and 255 characters: %w", core_errors.ErrInvalidArgument)
	}

	if len(r.Slug) < 2 || len(r.Slug) > 64 || !slugRegex.MatchString(r.Slug) {
		return fmt.Errorf("restaurant slug must be 2-64 characters, lowercase alphanumeric and hyphens only: %w", core_errors.ErrInvalidArgument)
	}

	if r.AvgDiningDurationMin < 5 || r.AvgDiningDurationMin > 360 {
		return fmt.Errorf("avg dining duration must be between 5 and 360 minutes: %w", core_errors.ErrInvalidArgument)
	}

	if r.CallTimeoutMin < 1 || r.CallTimeoutMin > 60 {
		return fmt.Errorf("call timeout must be between 1 and 60 minutes: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
