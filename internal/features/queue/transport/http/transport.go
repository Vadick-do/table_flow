package queue_transport_http

import (
	"context"
	"net/http"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_http_server "github.com/Vadick-do/table_flow/internal/core/transport/http/server"
	queue_service "github.com/Vadick-do/table_flow/internal/features/queue/service"
	"github.com/google/uuid"
)

type QueueHTTPHandler struct {
	queueService QueueService
}

type QueueService interface {
	JoinQueue(
		ctx context.Context,
		cmd queue_service.JoinQueueCommand,
	) (domain.QueueEntry, int, error)
	GetQueueStatus(
		ctx context.Context,
		token *string,
	) (domain.QueueEntry, int, error)
	PostAction(
		ctx context.Context,
		cmd queue_service.QueueActionCommand,
	) (domain.QueueEntry, int, error)
	GetHostess(
		ctx context.Context,
		restaurantID uuid.UUID,
		hallID *uuid.UUID,
		queueStatus *string,
	) ([]domain.QueueEntry, error)
	PostCall(
		ctx context.Context,
		queueEntryID uuid.UUID,
		version int,
		tableID *uuid.UUID,
		tableVersion *int,
	) (domain.QueueEntry, string, error)
	PushKey() string
	Subscribe(context.Context, string, domain.PushSubscription) error
	Cancel(context.Context, uuid.UUID, int) (domain.QueueEntry, error)
	ExtendHold(context.Context, uuid.UUID, int) (domain.QueueEntry, error)
	PostSeat(
		ctx context.Context,
		queueEntryID uuid.UUID,
		tableID uuid.UUID,
		queueVersion int,
		tableVersion int,
	) (domain.QueueEntry, error)
	PostNoShow(
		ctx context.Context,
		queueEntryID uuid.UUID,
		version int,
	) (domain.QueueEntry, error)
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
		{
			Method:  http.MethodGet,
			Path:    "/hostess/queue",
			Handler: h.GetHostess,
		},
		{
			Method:  http.MethodPost,
			Path:    "/hostess/queue/{id}/call",
			Handler: h.PostCall,
		},
		{
			Method:  http.MethodPost,
			Path:    "/hostess/queue/{id}/seat",
			Handler: h.PostSeat,
		},
		{Method: http.MethodGet, Path: "/queue/push-key", Handler: h.PushKey},
		{Method: http.MethodPut, Path: "/queue/{token}/push", Handler: h.Subscribe},
		{Method: http.MethodPost, Path: "/hostess/queue/{id}/no-show", Handler: h.staffAction(h.queueService.PostNoShow)},
		{Method: http.MethodPost, Path: "/hostess/queue/{id}/cancel", Handler: h.staffAction(h.queueService.Cancel)},
		{Method: http.MethodPost, Path: "/hostess/queue/{id}/extend", Handler: h.staffAction(h.queueService.ExtendHold)},
	}
}
