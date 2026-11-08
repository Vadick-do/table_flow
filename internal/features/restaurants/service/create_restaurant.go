package restaurants_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func (s *RestaurantsService) CreateRestaurant(
	ctx context.Context,
	restaurant domain.Restaurant,
) (domain.Restaurant, error) {
	if err := restaurant.Validate(); err != nil {
		return domain.Restaurant{}, fmt.Errorf("validate restaurant domain: %w", err)
	}

	restaurant, err := s.restaurantsRepository.CreateRestaurant(ctx, restaurant)
	if err != nil {
		return domain.Restaurant{}, fmt.Errorf("create restaurant: %w", err)
	}

	return restaurant, nil
}
