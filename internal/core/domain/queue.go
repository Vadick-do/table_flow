package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

type QueueEntry struct {
	ID                 uuid.UUID
	RestaurantID       uuid.UUID
	HallID             *uuid.UUID
	TicketNumber       string
	SessionToken       string
	GuestName          string
	Phone              *string
	GuestCount         int
	Comment            *string
	PreferredChannel   NotificationChannel
	MessengerUserID    *string
	MessengerChatID    *string
	Status             QueueStatus
	AssignedTableID    *uuid.UUID
	DelayMinutes       int
	CancellationReason *string
	Version            int
	CreatedAt          time.Time
	CalledAt           *time.Time
	HoldUntil          *time.Time
	ConfirmedAt        *time.Time
	SeatedAt           *time.Time
	CompletedAt        *time.Time
	AnonymizedAt       *time.Time
	UpdatedAt          time.Time
}

func NewQueueEntryUninitialized(
	restaurantID uuid.UUID,
	hallID *uuid.UUID,
	ticketNumber string,
	sessionToken string,
	guestName string,
	phone *string,
	guestCount int,
	comment *string,
	preferredChannel NotificationChannel,
) *QueueEntry {
	if preferredChannel == "" {
		preferredChannel = NotificationChannelWeb
	}
	now := time.Now().UTC()
	return &QueueEntry{
		ID:               uuid.New(),
		RestaurantID:     restaurantID,
		HallID:           hallID,
		TicketNumber:     ticketNumber,
		SessionToken:     sessionToken,
		GuestName:        guestName,
		Phone:            phone,
		GuestCount:       guestCount,
		Comment:          comment,
		PreferredChannel: preferredChannel,
		Status:           QueueStatusWaiting,
		DelayMinutes:     0,
		Version:          1,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
}

func (q *QueueEntry) Validate() error {
	if q.ID == uuid.Nil {
		return fmt.Errorf("queue entry id is required: %w", core_errors.ErrInvalidArgument)
	}

	if q.RestaurantID == uuid.Nil {
		return fmt.Errorf("restaurant id is required: %w", core_errors.ErrInvalidArgument)
	}

	if strings.TrimSpace(q.TicketNumber) == "" {
		return fmt.Errorf("ticket number is required: %w", core_errors.ErrInvalidArgument)
	}

	if len(q.SessionToken) < 32 {
		return fmt.Errorf("valid session token is required: %w", core_errors.ErrInvalidArgument)
	}

	name := strings.TrimSpace(q.GuestName)
	if count := utf8.RuneCountInString(name); count < 2 || count > 100 {
		return fmt.Errorf("guest name must be between 2 and 100 characters: %w", core_errors.ErrInvalidArgument)
	}

	if q.GuestCount < 1 || q.GuestCount > 50 {
		return fmt.Errorf("guest count must be between 1 and 50: %w", core_errors.ErrInvalidArgument)
	}

	switch q.Status {
	case QueueStatusWaiting, QueueStatusCalled, QueueStatusConfirmed,
		QueueStatusDelayed, QueueStatusSeated, QueueStatusCancelled, QueueStatusNoShow:
	default:
		return fmt.Errorf("invalid queue status: %w", core_errors.ErrInvalidArgument)
	}

	switch q.PreferredChannel {
	case NotificationChannelWeb, NotificationChannelNone:
	default:
		return fmt.Errorf("invalid notification channel: %w", core_errors.ErrInvalidArgument)
	}

	if q.Version < 1 {
		return fmt.Errorf("version must be greater than or equal to 1: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

type PushSubscription struct {
	Endpoint string
	P256dh   string
	Auth     string
}
