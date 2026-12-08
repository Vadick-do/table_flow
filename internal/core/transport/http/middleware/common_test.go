package core_http_middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestLoggerRedactsTicketPathsAndOmitsQuery(t *testing.T) {
	tests := []struct {
		name   string
		method string
		target string
		want   string
	}{
		{"status", http.MethodGet, "/api/v1/queue/status/ticket-secret", "/api/v1/queue/status/{token}"},
		{"action", http.MethodPost, "/api/v1/queue/ticket-secret/action", "/api/v1/queue/{token}/action"},
		{"push", http.MethodPut, "/api/v1/queue/ticket-secret/push", "/api/v1/queue/{token}/push"},
		{"escaped token", http.MethodGet, "/api/v1/queue/status/%74icket-secret", "/api/v1/queue/status/{token}"},
		{"redirected path", http.MethodGet, "/api/v1/queue//status/ticket-secret", "/api/v1/queue/status/{token}"},
		{"query", http.MethodGet, "/api/v1/hostess/queue?contact=private", "/api/v1/hostess/queue"},
		{"ordinary path", http.MethodPost, "/api/v1/queue/join", "/api/v1/queue/join"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, observed := observer.New(zap.DebugLevel)
			log := &core_logger.Logger{Logger: zap.New(core)}
			handler := Logger(log)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				core_logger.FromContext(r.Context()).Debug("request")
			}))

			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(tt.method, tt.target, nil))

			if got := observed.Len(); got != 1 {
				t.Fatalf("got %d log entries, want 1", got)
			}
			if got := observed.All()[0].ContextMap()["url"]; got != tt.want {
				t.Errorf("logged URL = %q, want %q", got, tt.want)
			}
		})
	}
}
