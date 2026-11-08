package restaurants_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

type PatchRestaurantRequest struct {
	IsQueueOpen *bool `json:"is_queue_open" validate:"required"`
}

type PatchRestaurantResponse RestaurantDTOResponse

func (h *RestaurantsHTTPHandler) PatchRestaurant(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	restaurantID, err := core_http_utils.GetIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get restaurant id path value")
		return
	}

	var request PatchRestaurantRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "decode and validate request")
		return
	}

	restaurantDomain, err := h.restaurantsService.PatchRestaurant(ctx, restaurantID, request.IsQueueOpen)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch restaurant")
		return
	}

	response := PatchRestaurantResponse(restaurantDTOFromDomain(restaurantDomain))
	responseHandler.JSONResponse(response, http.StatusOK)
}
