package tables_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	"github.com/google/uuid"
)

type CreateTableRequest struct {
	RestaurantID uuid.UUID `json:"restaurant_id" validate:"required"`
	HallID       uuid.UUID `json:"hall_id" validate:"required"`
	TableNumber  string    `json:"table_number" validate:"required,min=1,max=32"`
	MaxSeats     int       `json:"max_seats" validate:"required,min=1,max=50"`
	MinSeats     *int      `json:"min_seats,omitempty" validate:"omitempty,min=1"`
}

type CreateTableResponse TableDTOResponse

func (h *TablesHTTPHandler) CreateTable(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request CreateTableRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	tableDomain := tableDomainFromDTO(request)
	tableDomain, err := h.tablesService.CreateTable(ctx, tableDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create table")
		return
	}

	response := CreateTableResponse(tableDTOFromDomain(tableDomain))
	responseHandler.JSONResponse(response, http.StatusCreated)
}
