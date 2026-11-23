package tables_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

type PatchTableRequest struct {
	Status  string `json:"status" validate:"required,oneof=free occupied cleaning reserved"`
	Version int    `json:"version" validate:"required,min=1"`
}

type PatchTableResponse TableDTOResponse

func (h *TablesHTTPHandler) PatchTable(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	tableID, err := core_http_utils.GetIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get table id path value")
		return
	}

	var request PatchTableRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	tableDomain, err := h.tablesService.PatchTable(ctx, tableID, request.Status, request.Version)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch table")
		return
	}

	response := PatchTableResponse(tableDTOFromDomain(tableDomain))
	responseHandler.JSONResponse(response, http.StatusOK)
}
