package queue_transport_http

import (
	"net/http"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_http_request "github.com/Vadick-do/table_flow/internal/core/transport/http/request"
	core_http_response "github.com/Vadick-do/table_flow/internal/core/transport/http/response"
	core_http_utils "github.com/Vadick-do/table_flow/internal/core/transport/http/utils"
)

func (h *QueueHTTPHandler) PushKey(rw http.ResponseWriter, r *http.Request) {
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(r.Context()), rw)
	response.JSONResponse(map[string]string{"public_key": h.queueService.PushKey()}, http.StatusOK)
}

func (h *QueueHTTPHandler) Subscribe(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	response := core_http_response.NewHTTPResponseHandler(core_logger.FromContext(ctx), rw)
	token, err := core_http_utils.GetStringPathValue(r, "token")
	if err != nil {
		response.ErrorResponse(err, "invalid ticket")
		return
	}

	var request struct {
		Endpoint string `json:"endpoint" validate:"required,max=2048"`
		Keys     struct {
			P256dh string `json:"p256dh" validate:"required,max=100"`
			Auth   string `json:"auth" validate:"required,max=32"`
		} `json:"keys"`
	}
	r.Body = http.MaxBytesReader(rw, r.Body, 4096)
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		response.ErrorResponse(err, "invalid push subscription")
		return
	}

	sub := domain.PushSubscription{Endpoint: request.Endpoint, P256dh: request.Keys.P256dh, Auth: request.Keys.Auth}
	if err := h.queueService.Subscribe(ctx, *token, sub); err != nil {
		response.ErrorResponse(err, "failed to subscribe to web push")
		return
	}
	response.JSONResponse(map[string]bool{"subscribed": true}, http.StatusOK)
}
