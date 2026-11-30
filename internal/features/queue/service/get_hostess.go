package queue_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

func (s *QueueService) GetHostess(
	ctx context.Context,
	restaurantID uuid.UUID,
	hallID *uuid.UUID,
	queueStatus *string,
) ([]domain.QueueEntry, error) {
	var status *domain.QueueStatus
	if queueStatus != nil {
		parsed := domain.QueueStatus(*queueStatus)
		if !parsed.IsValid() {
			return nil, fmt.Errorf("invalid queue status %q: %w", *queueStatus, core_errors.ErrInvalidArgument)
		}
		status = &parsed
	}

	queueEntries, err := s.queueRepository.GetHostess(ctx, restaurantID, hallID, status)
	if err != nil {
		return []domain.QueueEntry{}, fmt.Errorf("get hostess: %w", err)
	}

	return queueEntries, nil
}
