package queue_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	"github.com/google/uuid"
)

type JoinQueueRequest struct {
	RestaurantID     uuid.UUID  `json:"restaurant_id" validate:"required"`
	HallID           *uuid.UUID `json:"hall_id" validate:"omitempty"`
	GuestName        string     `json:"guest_name" validate:"required,min=2,max=100"`
	Phone            *string    `json:"phone" validate:"omitempty,min=10,max=20"`
	GuestCount       int        `json:"guest_count" validate:"required,min=1,max=50"`
	Comment          *string    `json:"comment" validate:"omitempty,max=500"`
	PreferredChannel *string    `json:"preferred_channel" validate:"omitempty,oneof=web telegram max none"`
}

type JoinQueueResponse JoinQueueDTOResponse

func (h *QueueHTTPHandler) JoinQueue(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request JoinQueueRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	cmd := joinQueueCommandFromDTO(request)
	joinQueueDomain, position, estimatedWaitMin, err := h.queueService.JoinQueue(ctx, cmd)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to join guest in queue")
		return
	}

	response := queueDTOFromDomain(joinQueueDomain, position, estimatedWaitMin)
	responseHandler.JSONResponse(response, http.StatusCreated)
}
