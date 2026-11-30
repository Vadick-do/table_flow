package queue_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
	"github.com/google/uuid"
)

type PostSeatRequest struct {
	TableID      uuid.UUID `json:"table_id" validate:"required"`
	QueueVersion int       `json:"queue_version" validate:"required,min=1"`
	TableVersion int       `json:"table_version" validate:"required,min=1"`
}

type PostSeatResponse HostessDTO

func (h *QueueHTTPHandler) PostSeat(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	queueEntryID, err := core_http_utils.GetIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get queue entry id path value")
		return
	}

	var request PostSeatRequest
	if err = core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	queueEntryDomain, err := h.queueService.PostSeat(ctx, queueEntryID, request.TableID, request.QueueVersion, request.TableVersion)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to post seat")
		return
	}

	response := PostSeatResponse(hostessDTOFromDomain(queueEntryDomain))
	responseHandler.JSONResponse(response, http.StatusOK)
}
