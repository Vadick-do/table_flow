package queue_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

type GetQueueStatusResponse QueueStatusDTOResponse

func (h *QueueHTTPHandler) GetQueueStatus(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	token, err := core_http_utils.GetStringPathValue(r, "token")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get token path value")
		return
	}

	queueDomain, position, estimatedWaitMin, err := h.queueService.GetQueueStatus(ctx, token)
	if err != nil {
		responseHandler.ErrorResponse(err, "faield to get queue status")
		return
	}

	response := GetQueueStatusResponse(queueStatusDTOFromDomain(queueDomain, position, estimatedWaitMin))
	responseHandler.JSONResponse(response, http.StatusOK)
}
