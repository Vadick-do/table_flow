package queue_transport_http

import (
	"time"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	queue_service "github.com/Vadick-do/table_flow/internal/features/queue/service"
	"github.com/google/uuid"
)

type JoinQueueDTOResponse struct {
	ID               uuid.UUID  `json:"id"`
	RestaurantID     uuid.UUID  `json:"restaurant_id"`
	HallID           *uuid.UUID `json:"hall_id,omitempty"`
	TicketNumber     string     `json:"ticket_number"`
	SessionToken     string     `json:"session_token"`
	Status           string     `json:"status"`
	Position         int        `json:"position"`
	EstimatedWaitMin int        `json:"estimated_wait_min"`
	GuestName        string     `json:"guest_name"`
	GuestCount       int        `json:"guest_count"`
	CreatedAt        time.Time  `json:"created_at"`
}

type QueueStatusDTOResponse struct {
	ID               uuid.UUID  `json:"id"`
	RestaurantID     uuid.UUID  `json:"restaurant_id"`
	HallID           *uuid.UUID `json:"hall_id,omitempty"`
	TicketNumber     string     `json:"ticket_number"`
	Status           string     `json:"status"`
	Position         int        `json:"position"`
	EstimatedWaitMin int        `json:"estimated_wait_min"`
	GuestName        string     `json:"guest_name"`
	GuestCount       int        `json:"guest_count"`
	CalledAt         *time.Time `json:"called_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

func queueDTOFromDomain(queueEntry domain.QueueEntry, position int, estimatedWaitMin int) JoinQueueDTOResponse {
	return JoinQueueDTOResponse{
		ID:               queueEntry.ID,
		RestaurantID:     queueEntry.RestaurantID,
		HallID:           queueEntry.HallID,
		TicketNumber:     queueEntry.TicketNumber,
		SessionToken:     queueEntry.SessionToken,
		Status:           string(queueEntry.Status),
		Position:         position,
		EstimatedWaitMin: estimatedWaitMin,
		GuestName:        queueEntry.GuestName,
		GuestCount:       queueEntry.GuestCount,
		CreatedAt:        queueEntry.CreatedAt,
	}
}

func queueStatusDTOFromDomain(queueEntry domain.QueueEntry, position int, estimatedWaitMin int) QueueStatusDTOResponse {
	return QueueStatusDTOResponse{
		ID:               queueEntry.ID,
		RestaurantID:     queueEntry.RestaurantID,
		HallID:           queueEntry.HallID,
		TicketNumber:     queueEntry.TicketNumber,
		Status:           string(queueEntry.Status),
		Position:         position,
		EstimatedWaitMin: estimatedWaitMin,
		GuestName:        queueEntry.GuestName,
		GuestCount:       queueEntry.GuestCount,
		CalledAt:         queueEntry.CalledAt,
		CreatedAt:        queueEntry.CreatedAt,
	}
}

func joinQueueCommandFromDTO(dto JoinQueueRequest) queue_service.JoinQueueCommand {
	preferredChannel := ""
	if dto.PreferredChannel != nil {
		preferredChannel = *dto.PreferredChannel
	}

	return queue_service.JoinQueueCommand{
		RestaurantID:     dto.RestaurantID,
		HallID:           dto.HallID,
		GuestName:        dto.GuestName,
		Phone:            dto.Phone,
		GuestCount:       dto.GuestCount,
		Comment:          dto.Comment,
		PreferredChannel: preferredChannel,
	}
}

func queueActionCommandFromDTO(dto PostActionRequest, token *string) queue_service.QueueActionCommand {
	return queue_service.QueueActionCommand{
		Token:              *token,
		Action:             dto.Action,
		CancellationReason: dto.CancellationReason,
	}
}
