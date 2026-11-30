package queue_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

func (h *QueueHTTPHandler) GetHostess(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	restaurantID, err := core_http_utils.GetIDQueryParam(r, "restaurant_id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get restaurant id query param")
		return
	}

	hallID, err := core_http_utils.GetOptionalIDQueryParam(r, "hall_id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get hall id optional query param")
		return
	}

	queueStatus := core_http_utils.GetOptionalStringQueryParam(r, "status")

	queueDomains, err := h.queueService.GetHostess(ctx, restaurantID, hallID, queueStatus)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get hostess")
		return
	}

	response := queueEntriesDTOFromDomains(queueDomains)
	responseHandler.JSONResponse(response, http.StatusOK)
}
