package restaurants_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func (s *RestaurantsService) GetSlugInfo(
	ctx context.Context,
	slug string,
) (domain.Restaurant, []domain.Hall, error) {
	restaurant, halls, err := s.restaurantsRepository.GetSlugInfo(ctx, slug)
	if err != nil {
		return domain.Restaurant{}, []domain.Hall{}, fmt.Errorf("get slug info: %w", err)
	}

	return restaurant, halls, nil
}
