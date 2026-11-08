package restaurants_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
)

type CreateRestaurantRequest struct {
	Name                 string `json:"name" validate:"required,min=2,max=255"`
	Slug                 string `json:"slug" validate:"required,min=2,max=64,lowercase"`
	AvgDiningDurationMin *int   `json:"avg_dining_duration_min,omitempty" validate:"omitempty,min=5,max=360"`
	CallTimeoutMin       *int   `json:"call_timeout_min,omitempty" validate:"omitempty,min=1,max=60"`
}

type CreateRestaurantResponse RestaurantDTOResponse

func (h *RestaurantsHTTPHandler) CreateRestaurant(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request CreateRestaurantRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	restaurantDomain := restaurantDomainFromDTO(request)
	restaurantDomain, err := h.restaurantsService.CreateRestaurant(ctx, restaurantDomain)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create restaurant")
		return
	}

	response := CreateRestaurantResponse(restaurantDTOFromDomain(restaurantDomain))
	responseHandler.JSONResponse(response, http.StatusCreated)
}
