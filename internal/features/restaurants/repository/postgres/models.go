package restaurants_postgres_repository

import (
	"time"

	"github.com/google/uuid"
)

type RestaurantModel struct {
	ID                   uuid.UUID
	Name                 string
	Slug                 string
	IsQueueOpen          bool
	AvgDiningDurationMin int
	CallTimeoutMin       int
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type HallModel struct {
	ID           uuid.UUID
	RestaurantID uuid.UUID
	Name         string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
