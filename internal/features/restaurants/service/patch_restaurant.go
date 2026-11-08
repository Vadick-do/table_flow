package restaurants_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (s *RestaurantsService) PatchRestaurant(
	ctx context.Context,
	restaurantID uuid.UUID,
	isQueueOpen *bool,
) (domain.Restaurant, error) {
	restaurant, err := s.restaurantsRepository.PatchRestaurant(ctx, restaurantID, isQueueOpen)
	if err != nil {
		return domain.Restaurant{}, fmt.Errorf("patch restaurant: %w", err)
	}

	return restaurant, nil
}
