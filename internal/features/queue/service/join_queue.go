package queue_service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/Vadick-do/table_flow/internal/core/domain"
)

func (s *QueueService) JoinQueue(
	ctx context.Context,
	cmd JoinQueueCommand,
) (domain.QueueEntry, int, error) {
	sessionToken, err := generateSessionToken()
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("generate session token: %w", err)
	}

	queueEntryDomain := domain.NewQueueEntryUninitialized(
		cmd.RestaurantID,
		cmd.HallID,
		"",
		sessionToken,
		cmd.GuestName,
		cmd.Phone,
		cmd.GuestCount,
		cmd.Comment,
		domain.NotificationChannel(cmd.PreferredChannel),
	)

	queueEntry, position, err := s.queueRepository.JoinQueue(ctx, *queueEntryDomain)
	if err != nil {
		return domain.QueueEntry{}, 0, fmt.Errorf("join guest in queue: %w", err)
	}

	return queueEntry, position, nil
}

func generateSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto rand read: %w", err)
	}
	return hex.EncodeToString(b), nil
}
