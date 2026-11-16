package domain

import (
	"fmt"
	"strings"
	"time"

	core_errors "github.com/Vadick-do/table_flow/internal/core/errors"
	"github.com/google/uuid"
)

type QueueStatus string

const (
	QueueStatusWaiting   QueueStatus = "waiting"
	QueueStatusCalled    QueueStatus = "called"
	QueueStatusConfirmed QueueStatus = "confirmed"
	QueueStatusDelayed   QueueStatus = "delayed"
	QueueStatusSeated    QueueStatus = "seated"
	QueueStatusCancelled QueueStatus = "cancelled"
	QueueStatusNoShow    QueueStatus = "no_show"
)

type NotificationChannel string

const (
	NotificationChannelWeb      NotificationChannel = "web"
	NotificationChannelTelegram NotificationChannel = "telegram"
	NotificationChannelMax      NotificationChannel = "max"
	NotificationChannelNone     NotificationChannel = "none"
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

func NewQueueEntry(
	id uuid.UUID,
	restaurantID uuid.UUID,
	hallID *uuid.UUID,
	ticketNumber string,
	sessionToken string,
	guestName string,
	phone *string,
	guestCount int,
	comment *string,
	preferredChannel NotificationChannel,
	messengerUserID *string,
	messengerChatID *string,
	status QueueStatus,
	assignedTableID *uuid.UUID,
	delayMinutes int,
	cancellationReason *string,
	version int,
	createdAt time.Time,
	calledAt *time.Time,
	confirmedAt *time.Time,
	seatedAt *time.Time,
	completedAt *time.Time,
	anonymizedAt *time.Time,
	updatedAt time.Time,
) *QueueEntry {
	return &QueueEntry{
		ID:                 id,
		RestaurantID:       restaurantID,
		HallID:             hallID,
		TicketNumber:       ticketNumber,
		SessionToken:       sessionToken,
		GuestName:          guestName,
		Phone:              phone,
		GuestCount:         guestCount,
		Comment:            comment,
		PreferredChannel:   preferredChannel,
		MessengerUserID:    messengerUserID,
		MessengerChatID:    messengerChatID,
		Status:             status,
		AssignedTableID:    assignedTableID,
		DelayMinutes:       delayMinutes,
		CancellationReason: cancellationReason,
		Version:            version,
		CreatedAt:          createdAt,
		CalledAt:           calledAt,
		ConfirmedAt:        confirmedAt,
		SeatedAt:           seatedAt,
		CompletedAt:        completedAt,
		AnonymizedAt:       anonymizedAt,
		UpdatedAt:          updatedAt,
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
	if len(name) < 2 || len(name) > 100 {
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
	case NotificationChannelWeb, NotificationChannelTelegram,
		NotificationChannelMax, NotificationChannelNone:
	default:
		return fmt.Errorf("invalid notification channel: %w", core_errors.ErrInvalidArgument)
	}

	if q.Version < 1 {
		return fmt.Errorf("version must be greater than or equal to 1: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
