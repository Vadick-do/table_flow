package queue_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

type PostActionRequest struct {
	Action             string  `json:"action" validate:"required,oneof=cancel confirm"`
	CancellationReason *string `json:"cancellation_reason" validate:"omitempty,max=500"`
}

type PostActionResponse QueueStatusDTOResponse

func (h *QueueHTTPHandler) PostAction(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	token, err := core_http_utils.GetStringPathValue(r, "token")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get token path value")
		return
	}

	var request PostActionRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "decode and validate request")
		return
	}

	cmd := queueActionCommandFromDTO(request, token)
	queueDomain, position, estimatedWaitMin, err := h.queueService.PostAction(ctx, cmd)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to post action")
		return
	}

	response := PostActionResponse(queueStatusDTOFromDomain(queueDomain, position, estimatedWaitMin))
	responseHandler.JSONResponse(response, http.StatusOK)
}
