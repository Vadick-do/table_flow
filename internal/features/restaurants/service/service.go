package restaurants_service

import (
	"context"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

type RestaurantsService struct {
	restaurantsRepository RestaurantsRepository
}

type RestaurantsRepository interface {
	CreateRestaurant(
		ctx context.Context,
		restaurant domain.Restaurant,
	) (domain.Restaurant, error)
	CreateHall(
		ctx context.Context,
		hall domain.Hall,
	) (domain.Hall, error)
	GetSlugInfo(
		ctx context.Context,
		slug string,
	) (domain.Restaurant, []domain.Hall, error)
	PatchRestaurant(
		ctx context.Context,
		restaurantID uuid.UUID,
		isQueueOpen *bool,
	) (domain.Restaurant, error)
}

func NewRestaurantsService(
	restaurantsRepository RestaurantsRepository,
) *RestaurantsService {
	return &RestaurantsService{
		restaurantsRepository: restaurantsRepository,
	}
}
