package queue_service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

func (s *QueueService) JoinQueue(
	ctx context.Context,
	cmd JoinQueueCommand,
) (domain.QueueEntry, int, int, error) {
	sessionToken, err := generateSessionToken()
	if err != nil {
		return domain.QueueEntry{}, 0, 0, fmt.Errorf("generate session token: %w", err)
	}

	ticketNumber, err := s.generateTicketNumber(ctx, cmd.RestaurantID)
	if err != nil {
		return domain.QueueEntry{}, 0, 0, fmt.Errorf("create ticket number: %w", err)
	}

	queueEntryDomain := domain.NewQueueEntryUninitialized(
		cmd.RestaurantID,
		cmd.HallID,
		ticketNumber,
		sessionToken,
		cmd.GuestName,
		cmd.Phone,
		cmd.GuestCount,
		cmd.Comment,
		domain.NotificationChannel(cmd.PreferredChannel),
	)

	if err := queueEntryDomain.Validate(); err != nil {
		return domain.QueueEntry{}, 0, 0, fmt.Errorf("validate queue entry domain: %w", err)
	}

	queueEntry, position, err := s.queueRepository.JoinQueue(ctx, *queueEntryDomain)
	if err != nil {
		return domain.QueueEntry{}, 0, 0, fmt.Errorf("join guest in queue: %w", err)
	}

	estimatedWaitMin := max((position-1)*10, 5)

	return queueEntry, position, estimatedWaitMin, nil
}

func generateSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto rand read: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func (s *QueueService) generateTicketNumber(ctx context.Context, restaurantID uuid.UUID) (string, error) {
	count, err := s.queueRepository.CountTodayEntries(ctx, restaurantID)
	if err != nil {
		return "", fmt.Errorf("count today entries: %w", err)
	}

	ticketNumber := fmt.Sprintf("A-%02d", count+1)
	return ticketNumber, nil
}
