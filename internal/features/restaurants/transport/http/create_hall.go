package restaurants_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

type CreateHallRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}

type CreateHallResponse HallDTOResponse

func (h *RestaurantsHTTPHandler) CreateHall(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	restaurantID, err := core_http_utils.GetIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get restaurant id path value")
		return
	}

	var request CreateHallRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request")
		return
	}

	hallDomain := hallDomainFromDTO(request, restaurantID)
	hallDomain, err = h.restaurantsService.CreateHall(ctx, hallDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create hall")
		return
	}

	response := CreateHallResponse(hallDTOFromDomain(hallDomain))
	responseHandler.JSONResponse(response, http.StatusCreated)
}
