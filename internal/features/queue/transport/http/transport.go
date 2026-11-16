package queue_transport_http

import (
	"context"
	"net/http"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_http_server "github.com/Vadick-do/table_flow/internal/core/transport/http/server"
	queue_service "github.com/Vadick-do/table_flow/internal/features/queue/service"
)

type QueueHTTPHandler struct {
	queueService QueueService
}

type QueueService interface {
	JoinQueue(
		ctx context.Context,
		cmd queue_service.JoinQueueCommand,
	) (domain.QueueEntry, int, int, error)
	GetQueueStatus(
		ctx context.Context,
		token *string,
	) (domain.QueueEntry, int, int, error)
	PostAction(
		ctx context.Context,
		cmd queue_service.QueueActionCommand,
	) (domain.QueueEntry, int, int, error)
}

func NewQueueHTTPHandler(
	queueService QueueService,
) *QueueHTTPHandler {
	return &QueueHTTPHandler{
		queueService: queueService,
	}
}

func (h *QueueHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/queue/join",
			Handler: h.JoinQueue,
		},
		{
			Method:  http.MethodGet,
			Path:    "/queue/status/{token}",
			Handler: h.GetQueueStatus,
		},
		{
			Method:  http.MethodPost,
			Path:    "/queue/{token}/action",
			Handler: h.PostAction,
		},
	}
}
