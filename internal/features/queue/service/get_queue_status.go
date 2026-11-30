package queue_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func (s *QueueService) GetQueueStatus(
	ctx context.Context,
	token *string,
) (domain.QueueEntry, int, int, error) {
	queueEntry, position, err := s.queueRepository.GetQueueStatus(ctx, token)
	if err != nil {
		return domain.QueueEntry{}, 0, 0, fmt.Errorf("get queue status: %w", err)
	}

	if queueEntry.Status != domain.QueueStatusWaiting {
		return queueEntry, 0, 0, nil
	}

	estimatedWaitMin := max((position-1)*10, 5)

	return queueEntry, position, estimatedWaitMin, nil
}
