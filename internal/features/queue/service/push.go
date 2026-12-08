package queue_service

import (
	"context"
	"fmt"
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	queue_push "github.com/Vadick-do/table_flow/internal/features/queue/push"
)

func (s *QueueService) PushKey() string {
	return s.push.PublicKey
}

func (s *QueueService) Subscribe(ctx context.Context, token string, sub domain.PushSubscription) error {
	if s.PushKey() == "" || !queue_push.ValidSubscription(sub) {
		return fmt.Errorf("web push unavailable or invalid subscription: %w", core_errors.ErrInvalidArgument)
	}
	return s.queueRepository.SavePush(ctx, token, sub)
}

func (s *QueueService) sendCallPush(ctx context.Context, entry domain.QueueEntry) string {
	if s.PushKey() == "" || entry.PreferredChannel != domain.NotificationChannelWeb {
		return ""
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
	defer cancel()

	subscriptions, err := s.queueRepository.PushSubscriptions(ctx, entry.ID)
	if err != nil {
		return "failed"
	}
	if len(subscriptions) == 0 {
		return ""
	}

	delivered := false
	for _, sub := range subscriptions {
		sent, expired := s.push.Send(ctx, entry, sub)
		delivered = delivered || sent
		if expired {
			_ = s.queueRepository.DeletePush(ctx, entry.ID, sub)
		}
		if ctx.Err() != nil {
			break
		}
	}
	if delivered {
		return "sent"
	}
	return "failed"
}
