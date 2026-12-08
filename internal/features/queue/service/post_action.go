package queue_service

import (
	"context"
	"fmt"
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
)

func (s *QueueService) PostAction(
	ctx context.Context,
	cmd QueueActionCommand,
) (domain.QueueEntry, int, error) {
	queueEntry, _, err := s.queueRepository.GetQueueStatus(ctx, &cmd.Token)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("get queue status: %w", err)
	}

	now := time.Now().UTC()

	switch cmd.Action {
	case "cancel":
		if queueEntry.Status == domain.QueueStatusSeated ||
			queueEntry.Status == domain.QueueStatusCancelled ||
			queueEntry.Status == domain.QueueStatusNoShow {
			return domain.QueueEntry{}, 0, fmt.Errorf("cannot cancel entry with status %s: %w", queueEntry.Status, core_errors.ErrConflict)
		}
		queueEntry.Status = domain.QueueStatusCancelled
		queueEntry.CancellationReason = cmd.CancellationReason
		queueEntry.CompletedAt = &now
		queueEntry.UpdatedAt = now

	case "confirm":
		if queueEntry.Status != domain.QueueStatusCalled && queueEntry.Status != domain.QueueStatusDelayed {
			return domain.QueueEntry{}, 0, fmt.Errorf("cannot confirm entry with status %s: %w", queueEntry.Status, core_errors.ErrConflict)
		}
		queueEntry.Status = domain.QueueStatusConfirmed
		queueEntry.ConfirmedAt = &now
		queueEntry.UpdatedAt = now

	case "delay":
		if queueEntry.Status != domain.QueueStatusCalled && queueEntry.Status != domain.QueueStatusConfirmed {
			return domain.QueueEntry{}, 0, fmt.Errorf("cannot delay entry with status %s: %w", queueEntry.Status, core_errors.ErrConflict)
		}
		queueEntry.Status = domain.QueueStatusDelayed

	default:
		return domain.QueueEntry{}, 0, fmt.Errorf("unknown action %s: %w", cmd.Action, core_errors.ErrInvalidArgument)
	}

	updatedEntry, err := s.queueRepository.PostAction(ctx, queueEntry)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("post queue action: %w", err)
	}

	return updatedEntry, 0, nil
}
