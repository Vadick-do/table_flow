package queue_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (s *QueueService) PostNoShow(
	ctx context.Context,
	queueEntryID uuid.UUID,
	version int,
) (domain.QueueEntry, error) {
	queueEntry, err := s.queueRepository.PostNoShow(ctx, queueEntryID, version)
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("post no show: %w", err)
	}

	return queueEntry, nil
}
