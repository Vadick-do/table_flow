package restaurants_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func (s *RestaurantsService) CreateHall(
	ctx context.Context,
	hall domain.Hall,
) (domain.Hall, error) {
	if err := hall.Validate(); err != nil {
		return domain.Hall{}, fmt.Errorf("validate hall domain: %w", err)
	}

	hall, err := s.restaurantsRepository.CreateHall(ctx, hall)
	if err != nil {
		return domain.Hall{}, fmt.Errorf("create hall: %w", err)
	}

	return hall, nil
}
