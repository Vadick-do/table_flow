package restaurants_transport_http

import (
	"context"
	"net/http"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_http_server "github.com/Vadick-do/table_flow/internal/core/transport/http/server"
	"github.com/google/uuid"
)

type RestaurantsHTTPHandler struct {
	restaurantsService RestaurantsService
}

type RestaurantsService interface {
	CreateRestaurant(
		ctx context.Context,
		restaurant domain.Restaurant,
	) (domain.Restaurant, error)
	CreateHall(
		ctx context.Context,
		hall domain.Hall,
	) (domain.Hall, error)
	GetSlugInfo(
		ctx context.Context,
		slug string,
	) (domain.Restaurant, []domain.Hall, error)
	PatchRestaurant(
		ctx context.Context,
		restaurantID uuid.UUID,
		isQueueOpen *bool,
	) (domain.Restaurant, error)
}

func NewRestaurantsHTTPHandler(
	restaurantsService RestaurantsService,
) *RestaurantsHTTPHandler {
	return &RestaurantsHTTPHandler{
		restaurantsService: restaurantsService,
	}
}

func (h *RestaurantsHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/restaurants",
			Handler: h.CreateRestaurant,
		},
		{
			Method:  http.MethodPost,
			Path:    "/restaurants/{id}/halls",
			Handler: h.CreateHall,
		},
		{
			Method:  http.MethodGet,
			Path:    "/public/restaurants/{slug}/info",
			Handler: h.GetSlugInfo,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/restaurants/{id}/queue-toggle",
			Handler: h.PatchRestaurant,
		},
	}
}
