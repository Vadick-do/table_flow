package queue_transport_http

import (
	"context"
	"net/http"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
	"github.com/google/uuid"
)

type staffActionRequest struct {
	Version int `json:"version" validate:"required,min=1"`
}

func (h *QueueHTTPHandler) staffAction(action func(context.Context, uuid.UUID, int) (domain.QueueEntry, error)) http.HandlerFunc {
	return func(rw http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		log := core_logger.FromContext(ctx)
		responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

		queueEntryID, err := core_http_utils.GetIDPathValue(r, "id")
		if err != nil {
			responseHandler.ErrorResponse(err, "get queue entry id path value")
			return
		}

		var request staffActionRequest
		if err = core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
			responseHandler.ErrorResponse(err, "failed to decode and validate request")
			return
		}

		queueEntryDomain, err := action(ctx, queueEntryID, request.Version)
		if err != nil {
			responseHandler.ErrorResponse(err, "failed to change queue entry")
			return
		}

		responseHandler.JSONResponse(hostessDTOFromDomain(queueEntryDomain), http.StatusOK)
	}
}
