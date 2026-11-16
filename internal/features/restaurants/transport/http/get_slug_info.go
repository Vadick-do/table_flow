package restaurants_transport_http

import (
	"net/http"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

type GetSlugInfoResponse PublicRestaurantInfoDTOResponse

func (h *RestaurantsHTTPHandler) GetSlugInfo(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHanlder := core_http_response.NewHTTPResponseHandler(log, rw)

	slug, err := core_http_utils.GetStringPathValue(r, "slug")
	if err != nil {
		responseHanlder.ErrorResponse(err, "failed to get slug path value")
		return
	}

	restaurantDomain, hallsDomains, err := h.restaurantsService.GetSlugInfo(ctx, *slug)
	if err != nil {
		responseHanlder.ErrorResponse(err, "failed to get slug info")
		return
	}

	hallsDTO := hallsDTOFromDomains(hallsDomains)
	response := GetSlugInfoResponse(slugInfoDTOFromDomains(restaurantDomain, hallsDTO))
	responseHanlder.JSONResponse(response, http.StatusOK)
}
