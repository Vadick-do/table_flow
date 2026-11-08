package restaurants_transport_http

import (
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

type RestaurantDTOResponse struct {
	ID                   uuid.UUID `json:"id"`
	Name                 string    `json:"name"`
	Slug                 string    `json:"slug"`
	IsQueueOpen          bool      `json:"is_queue_open"`
	AvgDiningDurationMin int       `json:"avg_dining_duration_min"`
	CallTimeoutMin       int       `json:"call_timeout_min"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type HallDTOResponse struct {
	ID           uuid.UUID `json:"id"`
	RestaurantID uuid.UUID `json:"restaurant_id"`
	Name         string    `json:"name"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type PublicHallResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type PublicRestaurantInfoDTOResponse struct {
	ID                   uuid.UUID            `json:"id"`
	Name                 string               `json:"name"`
	Slug                 string               `json:"slug"`
	IsQueueOpen          bool                 `json:"is_queue_open"`
	AvgDiningDurationMin int                  `json:"avg_dining_duration_min"`
	Halls                []PublicHallResponse `json:"halls"`
}

func restaurantDTOFromDomain(restaurant domain.Restaurant) RestaurantDTOResponse {
	return RestaurantDTOResponse{
		ID:                   restaurant.ID,
		Name:                 restaurant.Name,
		Slug:                 restaurant.Slug,
		IsQueueOpen:          restaurant.IsQueueOpen,
		AvgDiningDurationMin: restaurant.AvgDiningDurationMin,
		CallTimeoutMin:       restaurant.CallTimeoutMin,
		CreatedAt:            restaurant.CreatedAt,
		UpdatedAt:            restaurant.UpdatedAt,
	}
}

func restaurantDomainFromDTO(dto CreateRestaurantRequest) domain.Restaurant {
	var avgDuration, callTimeout int
	if dto.AvgDiningDurationMin != nil {
		avgDuration = *dto.AvgDiningDurationMin
	}
	if dto.CallTimeoutMin != nil {
		callTimeout = *dto.CallTimeoutMin
	}
	return *domain.NewRestaurantUnitialized(dto.Name, dto.Slug, avgDuration, callTimeout)
}

func hallDomainFromDTO(dto CreateHallRequest, restaurantID uuid.UUID) domain.Hall {
	return *domain.NewHallUnitialized(restaurantID, dto.Name)
}

func hallDTOFromDomain(hall domain.Hall) HallDTOResponse {
	return HallDTOResponse{
		ID:           hall.ID,
		RestaurantID: hall.RestaurantID,
		Name:         hall.Name,
		IsActive:     hall.IsActive,
		CreatedAt:    hall.CreatedAt,
		UpdatedAt:    hall.UpdatedAt,
	}
}

func hallsDTOFromDomains(halls []domain.Hall) []PublicHallResponse {
	hallsDTO := make([]PublicHallResponse, 0, len(halls))

	for i := range halls {
		hallsDTO = append(hallsDTO, PublicHallResponse{
			ID:   halls[i].ID,
			Name: halls[i].Name,
		})
	}

	return hallsDTO
}

func slugInfoDTOFromDomains(restaurant domain.Restaurant, halls []PublicHallResponse) PublicRestaurantInfoDTOResponse {
	return PublicRestaurantInfoDTOResponse{
		ID:                   restaurant.ID,
		Name:                 restaurant.Name,
		Slug:                 restaurant.Slug,
		IsQueueOpen:          restaurant.IsQueueOpen,
		AvgDiningDurationMin: restaurant.AvgDiningDurationMin,
		Halls:                halls,
	}
}
