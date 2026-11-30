package queue_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (s *QueueService) PostSeat(
	ctx context.Context,
	queueEntryID uuid.UUID,
	tableID uuid.UUID,
	queueVersion int,
	tableVersion int,
) (domain.QueueEntry, error) {
	queueEntry, err := s.queueRepository.PostSeat(ctx, queueEntryID, tableID, queueVersion, tableVersion)
	if err != nil {
		return domain.QueueEntry{}, fmt.Errorf("post seat: %w", err)
	}

	return queueEntry, nil
}
