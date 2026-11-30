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

type HostessDTO struct {
	ID               uuid.UUID                  `json:"id"`
	RestaurantID     uuid.UUID                  `json:"restaurant_id"`
	HallID           *uuid.UUID                 `json:"hall_id"`
	TicketNumber     string                     `json:"ticket_number"`
	GuestName        string                     `json:"guest_name"`
	Phone            *string                    `json:"phone"`
	GuestCount       int                        `json:"guest_count"`
	Comment          *string                    `json:"comment"`
	PreferredChannel domain.NotificationChannel `json:"preferred_channel"`
	Status           domain.QueueStatus         `json:"status"`
	AssignedTableID  *uuid.UUID                 `json:"assigned_table_id"`
	DelayMinutes     int                        `json:"delay_minutes"`
	Version          int                        `json:"version"`
	CreatedAt        time.Time                  `json:"created_at"`
	CalledAt         *time.Time                 `json:"called_at"`
	ConfirmedAt      *time.Time                 `json:"confirmed_at"`
	SeatedAt         *time.Time                 `json:"seated_at,omitempty"`
	CompletedAt      *time.Time                 `json:"completed_at,omitempty"`
	UpdatedAt        time.Time                  `json:"updated_at"`
}

type QueueEntriesDTOResponse struct {
	Entries []HostessDTO `json:"entries"`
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

func hostessDTOFromDomain(entry domain.QueueEntry) HostessDTO {
	return HostessDTO{
		ID:               entry.ID,
		RestaurantID:     entry.RestaurantID,
		HallID:           entry.HallID,
		TicketNumber:     entry.TicketNumber,
		GuestName:        entry.GuestName,
		Phone:            entry.Phone,
		GuestCount:       entry.GuestCount,
		Comment:          entry.Comment,
		PreferredChannel: entry.PreferredChannel,
		Status:           entry.Status,
		AssignedTableID:  entry.AssignedTableID,
		DelayMinutes:     entry.DelayMinutes,
		Version:          entry.Version,
		CreatedAt:        entry.CreatedAt,
		CalledAt:         entry.CalledAt,
		ConfirmedAt:      entry.ConfirmedAt,
		SeatedAt:         entry.SeatedAt,
		CompletedAt:      entry.CompletedAt,
		UpdatedAt:        entry.UpdatedAt,
	}
}

func queueEntriesDTOFromDomains(entries []domain.QueueEntry) QueueEntriesDTOResponse {
	hostessDTOs := make([]HostessDTO, 0, len(entries))
	for i := range entries {
		hostessDTOs = append(hostessDTOs, hostessDTOFromDomain(entries[i]))
	}

	return QueueEntriesDTOResponse{
		Entries: hostessDTOs,
	}
}
