package queue_service

import (
	"context"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

func (s *QueueService) PostCall(
	ctx context.Context,
	queueEntryID uuid.UUID,
	version int,
	tableID *uuid.UUID,
	tableVersion *int,
) (domain.QueueEntry, string, error) {
	if (tableID == nil) != (tableVersion == nil) || (tableID != nil && *tableID == uuid.Nil) {
		return domain.QueueEntry{}, "", fmt.Errorf("table_id and table_version must be provided together: %w", core_errors.ErrInvalidArgument)
	}
	queueEntry, err := s.queueRepository.PostCall(ctx, queueEntryID, version, tableID, tableVersion)
	if err != nil {
		return domain.QueueEntry{}, "", fmt.Errorf("post call: %w", err)
	}

	return queueEntry, s.sendCallPush(ctx, queueEntry), nil
}
