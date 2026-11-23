package tables_transport_http

import (
	"context"
	"net/http"

	"github.com/Vadick-do/table_flow/internal/core/domain"
	core_http_server "github.com/Vadick-do/table_flow/internal/core/transport/http/server"
	"github.com/google/uuid"
)

type TablesHTTPHandler struct {
	tablesService TablesService
}

type TablesService interface {
	CreateTable(
		ctx context.Context,
		table domain.Table,
	) (domain.Table, error)
	GetTables(
		ctx context.Context,
		restaurantID uuid.UUID,
		hallID *uuid.UUID,
		tableStatus *string,
	) ([]domain.Table, error)
	PatchTable(
		ctx context.Context,
		tableID uuid.UUID,
		status string,
		version int,
	) (domain.Table, error)
}

func NewTablesHTTPHandler(
	tablesService TablesService,
) *TablesHTTPHandler {
	return &TablesHTTPHandler{
		tablesService: tablesService,
	}
}

func (h *TablesHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/tables",
			Handler: h.CreateTable,
		},
		{
			Method:  http.MethodGet,
			Path:    "/hostess/tables",
			Handler: h.GetTables,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/hostess/tables/{id}/status",
			Handler: h.PatchTable,
		},
	}
}
