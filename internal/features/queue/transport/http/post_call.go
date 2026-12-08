package queue_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
	"github.com/google/uuid"
)

type PostCallRequest struct {
	Version      int        `json:"version" validate:"required,min=1"`
	TableID      *uuid.UUID `json:"table_id"`
	TableVersion *int       `json:"table_version" validate:"omitempty,min=1"`
}

type PostCallResponse struct {
	HostessDTO
	PushStatus string `json:"push_status,omitempty"`
}

func (h *QueueHTTPHandler) PostCall(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	queueEntryID, err := core_http_utils.GetIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "get queue entry id path value")
		return
	}

	var request PostCallRequest
	if err = core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	queueEntryDomain, pushStatus, err := h.queueService.PostCall(ctx, queueEntryID, request.Version, request.TableID, request.TableVersion)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to post call")
		return
	}

	response := PostCallResponse{HostessDTO: hostessDTOFromDomain(queueEntryDomain), PushStatus: pushStatus}
	responseHandler.JSONResponse(response, http.StatusOK)
}
