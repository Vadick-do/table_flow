package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	core_logger "github.com/Vadick-do/table_flow/internal/core/logger"
	core_postgres_pool "github.com/Vadick-do/table_flow/internal/core/repository/postgres/pool"
	core_http_middleware "github.com/Vadick-do/table_flow/internal/core/transport/http/middleware"
	core_http_server "github.com/Vadick-do/table_flow/internal/core/transport/http/server"
	queue_push "github.com/Vadick-do/table_flow/internal/features/queue/push"
	queue_postgres_repository "github.com/Vadick-do/table_flow/internal/features/queue/repository/postgres"
	queue_service "github.com/Vadick-do/table_flow/internal/features/queue/service"
	queue_transport_http "github.com/Vadick-do/table_flow/internal/features/queue/transport/http"
	restaurants_postgres_repository "github.com/Vadick-do/table_flow/internal/features/restaurants/repository/postgres"
	restaurants_service "github.com/Vadick-do/table_flow/internal/features/restaurants/service"
	restaurants_transport_http "github.com/Vadick-do/table_flow/internal/features/restaurants/transport/http"
	tables_postgres_repository "github.com/Vadick-do/table_flow/internal/features/tables/repository/postgres"
	tables_service "github.com/Vadick-do/table_flow/internal/features/tables/service"
	tables_transport_http "github.com/Vadick-do/table_flow/internal/features/tables/transport/http"
	"go.uber.org/zap"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "-generate-vapid" {
		privateKey, publicKey, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("WEB_PUSH_PUBLIC_KEY=%s\nWEB_PUSH_PRIVATE_KEY=%s\n", publicKey, privateKey)
		return
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	logger, err := core_logger.NewLogger(core_logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger", err)
		os.Exit(1)
	}
	defer logger.Close()

	logger.Debug("initializing postgres connection pool")
	pool, err := core_postgres_pool.NewConnectionPool(
		ctx,
		core_postgres_pool.NewConfigMust(),
	)
	if err != nil {
		logger.Fatal("failed to init postgres connection pool", zap.Error(err))
	}
	defer pool.Close()

	logger.Debug("initializing feature", zap.String("feature", "restaurants"))

	restaurantsRepository := restaurants_postgres_repository.NewRestaurantsRepository(pool)
	restaurantsService := restaurants_service.NewRestaurantsService(restaurantsRepository)
	restaurantsTransportHTTP := restaurants_transport_http.NewRestaurantsHTTPHandler(restaurantsService)

	logger.Debug("initializing feature", zap.String("feature", "queue"))

	queueRepository := queue_postgres_repository.NewQueueRepository(pool)
	push, err := queue_push.New(os.Getenv("WEB_PUSH_PUBLIC_KEY"), os.Getenv("WEB_PUSH_PRIVATE_KEY"), os.Getenv("WEB_PUSH_SUBJECT"))
	if err != nil {
		logger.Fatal("configure web push", zap.Error(err))
	}
	queueService := queue_service.NewQueueService(queueRepository, push)

	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			if err := queueRepository.ExpireHolds(workerCtx); err != nil && workerCtx.Err() == nil {
				logger.Warn("failed to expire holds", zap.Error(err))
			}
			select {
			case <-workerCtx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	defer func() {
		stopWorker()
		<-workerDone
	}()

	queueTransportHTTP := queue_transport_http.NewQueueHTTPHandler(queueService)

	logger.Debug("initializing feature", zap.String("feature", "tables"))
	tablesRepository := tables_postgres_repository.NewTablesRepository(pool)
	tablesService := tables_service.NewTableService(tablesRepository)
	tablesTransportHTTP := tables_transport_http.NewTablesHTTPHandler(tablesService)

	logger.Debug("initializing HTTP server")
	httpConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(
		httpConfig,
		logger,
		core_http_middleware.CORS(httpConfig.AllowedOrigins),
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Panic(),
		core_http_middleware.Trace(),
	)

	apiVersionRouter := core_http_server.NewApiVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(restaurantsTransportHTTP.Routes()...)
	apiVersionRouter.RegisterRoutes(queueTransportHTTP.Routes()...)
	apiVersionRouter.RegisterRoutes(tablesTransportHTTP.Routes()...)
	httpServer.RegisterAPIRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("HTTP server run error", zap.Error(err))
	}
}
