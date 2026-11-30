package queue_service

import (
	"context"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

type QueueService struct {
	queueRepository QueueRepository
}

type QueueRepository interface {
	JoinQueue(
		ctx context.Context,
		queueEntry domain.QueueEntry,
	) (domain.QueueEntry, int, error)
	CountTodayEntries(
		ctx context.Context,
		restaurantID uuid.UUID,
	) (int, error)
	GetQueueStatus(
		ctx context.Context,
		token *string,
	) (domain.QueueEntry, int, error)
	PostAction(
		ctx context.Context,
		queueEntry domain.QueueEntry,
	) (domain.QueueEntry, error)
	GetHostess(
		ctx context.Context,
		restaurantID uuid.UUID,
		hallID *uuid.UUID,
		queueStatus *domain.QueueStatus,
	) ([]domain.QueueEntry, error)
	PostCall(
		ctx context.Context,
		queueEntryID uuid.UUID,
		version int,
	) (domain.QueueEntry, error)
	PostSeat(
		ctx context.Context,
		queueEntryID uuid.UUID,
		tableID uuid.UUID,
		queueVersion int,
		tableVersion int,
	) (domain.QueueEntry, error)
	PostNoShow(
		ctx context.Context,
		queueEntryID uuid.UUID,
		version int,
	) (domain.QueueEntry, error)
}

type JoinQueueCommand struct {
	RestaurantID     uuid.UUID
	HallID           *uuid.UUID
	GuestName        string
	Phone            *string
	GuestCount       int
	Comment          *string
	PreferredChannel string
}

type QueueActionCommand struct {
	Token              string
	Action             string
	CancellationReason *string
}

func NewQueueService(
	queueRepository QueueRepository,
) *QueueService {
	return &QueueService{
		queueRepository: queueRepository,
	}
}
