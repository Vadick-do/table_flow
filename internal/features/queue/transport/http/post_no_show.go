package queue_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

type PostNoShowRequest struct {
	Version int `json:"version" validate:"required,min=1"`
}

type PostNoShowResponse HostessDTO

func (h *QueueHTTPHandler) PostNoShow(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	queueEntryID, err := core_http_utils.GetIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "get queue entry id path value")
		return
	}

	var request PostNoShowRequest
	if err = core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	queueEntryDomain, err := h.queueService.PostNoShow(ctx, queueEntryID, request.Version)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to post no show")
		return
	}

	response := PostNoShowResponse(hostessDTOFromDomain(queueEntryDomain))
	responseHandler.JSONResponse(response, http.StatusOK)
}
