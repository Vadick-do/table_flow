package queue_postgres_repository

import (
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	"github.com/google/uuid"
)

type QueueEntryModel struct {
	ID                 uuid.UUID
	RestaurantID       uuid.UUID
	HallID             *uuid.UUID
	TicketNumber       string
	SessionToken       string
	GuestName          string
	Phone              *string
	GuestCount         int
	Comment            *string
	PreferredChannel   domain.NotificationChannel
	MessengerUserID    *string
	MessengerChatID    *string
	Status             domain.QueueStatus
	AssignedTableID    *uuid.UUID
	DelayMinutes       int
	CancellationReason *string
	Version            int
	CreatedAt          time.Time
	CalledAt           *time.Time
	ConfirmedAt        *time.Time
	SeatedAt           *time.Time
	CompletedAt        *time.Time
	AnonymizedAt       *time.Time
	UpdatedAt          time.Time
}
