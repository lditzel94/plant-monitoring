package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"go.uber.org/fx"

	infraAgent "github.com/lditzel94/plant-monitoring/internal/infrastructure/agent"
	infraAlert "github.com/lditzel94/plant-monitoring/internal/infrastructure/alert"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/config"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/database"
	httpinfra "github.com/lditzel94/plant-monitoring/internal/infrastructure/http"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/http/handlers"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/mqtt"
	"github.com/lditzel94/plant-monitoring/internal/infrastructure/observability"

	appAlert "github.com/lditzel94/plant-monitoring/internal/application/alert"
	appCare "github.com/lditzel94/plant-monitoring/internal/application/care"
	appHealth "github.com/lditzel94/plant-monitoring/internal/application/health"
	appPlant "github.com/lditzel94/plant-monitoring/internal/application/plant"
	appSensor "github.com/lditzel94/plant-monitoring/internal/application/sensor"
	appAgent "github.com/lditzel94/plant-monitoring/internal/application/agent"

	domainAgent "github.com/lditzel94/plant-monitoring/internal/domain/agent"
	domainAlert "github.com/lditzel94/plant-monitoring/internal/domain/alert"
	domainCare "github.com/lditzel94/plant-monitoring/internal/domain/care"
	domainHealth "github.com/lditzel94/plant-monitoring/internal/domain/health"
	domainPlant "github.com/lditzel94/plant-monitoring/internal/domain/plant"
	domainSensor "github.com/lditzel94/plant-monitoring/internal/domain/sensor"

	"github.com/lditzel94/plant-monitoring/pkg/clock"
	"github.com/lditzel94/plant-monitoring/pkg/uuid"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	app := fx.New(
		fx.Provide(func() *config.Config { return cfg }),
		fx.Provide(func(cfg *config.Config) config.HTTPConfig { return cfg.HTTP }),

		// Observability
		fx.Provide(
			provideLogger,
			provideMetrics,
			provideTracer,
		),

		// Core infrastructure
		fx.Provide(
			provideDatabase,
			provideUUIDGenerator,
			clock.NewClock,
		),

		// Repositories (as domain interfaces)
		fx.Provide(
			providePlantRepository,
			provideSpeciesRepository,
			provideSensorReadingRepository,
			provideSensorDeviceRepository,
			provideCareRepository,
			provideCareScheduleRepository,
			provideAlertRepository,
			provideAlertRuleRepository,
			provideHealthRepository,
		),

		// Agent no-ops (until LLM/vision are implemented)
		fx.Provide(
			provideNoopLLMClient,
			provideNoopVisionAnalyzer,
			provideNoopToolRegistry,
		),

		// Alert dispatcher
		fx.Provide(provideAlertDispatcher),

		// Application services
		fx.Provide(
			appPlant.NewService,
			appSensor.NewService,
			appAlert.NewService,
			appAlert.NewEvaluator,
			appSensor.NewIngestionHandler,
			appCare.NewService,
			appAgent.NewOrchestratorService,
			provideHealthService,
		),

		// MQTT
		fx.Provide(provideMQTTClient),

		// HTTP server
		fx.Provide(httpinfra.NewServer),

		// HTTP handlers
		fx.Provide(
			handlers.NewDocsHandler,
			handlers.NewAsyncAPIHandler,
			handlers.NewPlantHandler,
		),

		// Lifecycle
		fx.Invoke(registerHTTPHandlers),
		fx.Invoke(startMQTT),
		fx.Invoke(startHTTPServer),
		fx.Invoke(startMetricsServer),
	)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := app.Start(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start application: %v\n", err)
		os.Exit(1)
	}

	<-ctx.Done()

	if err := app.Stop(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "failed to stop application: %v\n", err)
		os.Exit(1)
	}
}

// — Observability —

func provideLogger(cfg *config.Config) (*observability.Logger, error) {
	return observability.NewLogger(cfg.Observability.Logging)
}

func provideMetrics(cfg *config.Config) *observability.Metrics {
	return observability.NewMetrics(cfg.Observability.Metrics)
}

func provideTracer(cfg *config.Config) (*observability.Tracer, error) {
	return observability.NewTracer(cfg.Observability.Tracing)
}

// — Core infrastructure —

func provideDatabase(cfg *config.Config, lc fx.Lifecycle) (*database.PostgresDB, error) {
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.Hook{OnStop: func(ctx context.Context) error {
		db.Close()
		return nil
	}})
	return db, nil
}

func provideUUIDGenerator() uuid.Generator {
	return uuid.NewGenerator()
}

// — Repositories —

func providePlantRepository(db *database.PostgresDB) domainPlant.Repository {
	return database.NewPostgresPlantRepository(db)
}

func provideSpeciesRepository(db *database.PostgresDB) domainPlant.SpeciesRepository {
	return database.NewPostgresSpeciesRepository(db)
}

func provideSensorReadingRepository(db *database.PostgresDB) domainSensor.Repository {
	return database.NewPostgresSensorReadingRepository(db)
}

func provideSensorDeviceRepository(db *database.PostgresDB) domainSensor.SensorRepository {
	return database.NewPostgresSensorDeviceRepository(db)
}

func provideCareRepository(db *database.PostgresDB) domainCare.Repository {
	return database.NewPostgresCareRepository(db)
}

func provideCareScheduleRepository(db *database.PostgresDB) domainCare.ScheduleRepository {
	return database.NewPostgresCareScheduleRepository(db)
}

func provideAlertRepository(db *database.PostgresDB) domainAlert.Repository {
	return database.NewPostgresAlertRepository(db)
}

func provideAlertRuleRepository(db *database.PostgresDB) domainAlert.RuleRepository {
	return database.NewPostgresAlertRuleRepository(db)
}

func provideHealthRepository(db *database.PostgresDB) domainHealth.Repository {
	return database.NewPostgresHealthRepository(db)
}

// — Agent no-ops —

func provideNoopLLMClient() domainAgent.LLMClient {
	return &infraAgent.NoopLLMClient{}
}

func provideNoopVisionAnalyzer() domainAgent.VisionAnalyzer {
	return &infraAgent.NoopVisionAnalyzer{}
}

func provideNoopToolRegistry() domainAgent.ToolRegistry {
	return &infraAgent.NoopToolRegistry{}
}

// — Alert dispatcher —

func provideAlertDispatcher(logger *observability.Logger) domainAlert.Dispatcher {
	return infraAlert.NewLogDispatcher(logger)
}

// — Health service (needs concrete orchestrator type) —

func provideHealthService(
	assessmentRepo domainHealth.Repository,
	sensorRepo domainSensor.Repository,
	orchestrator domainAgent.Orchestrator,
	visionAnalyzer domainAgent.VisionAnalyzer,
	uuidGen uuid.Generator,
	clk clock.Clock,
) *appHealth.Service {
	return appHealth.NewService(assessmentRepo, sensorRepo, orchestrator, visionAnalyzer, uuidGen, clk)
}

// — MQTT —

func provideMQTTClient(
	cfg *config.Config,
	handler *appSensor.IngestionHandler,
	logger *observability.Logger,
	metrics *observability.Metrics,
) (*mqtt.Client, error) {
	return mqtt.NewClient(cfg.MQTT, handler, logger, metrics)
}

// — HTTP handlers —

func providePlantHandler(service *appPlant.Service, logger *observability.Logger) *handlers.PlantHandler {
	return handlers.NewPlantHandler(service, logger)
}

// — Lifecycle hooks —

func registerHTTPHandlers(
	server *httpinfra.Server,
	docsHandler *handlers.DocsHandler,
	asyncAPIHandler *handlers.AsyncAPIHandler,
	plantHandler *handlers.PlantHandler,
) {
	docsHandler.RegisterRoutes(server.Router())
	asyncAPIHandler.RegisterRoutes(server.Router())

	server.Router().Route("/api/v1", func(r chi.Router) {
		plantHandler.RegisterRoutes(r)
	})
}

func startMQTT(lc fx.Lifecycle, client *mqtt.Client, logger *observability.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("starting mqtt client")
			return client.Start(ctx)
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("stopping mqtt client")
			return client.Stop(ctx)
		},
	})
}

func startHTTPServer(lc fx.Lifecycle, server *httpinfra.Server, logger *observability.Logger, cfg *config.Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := server.Start(); err != nil {
					logger.Error("http server error", observability.Error(err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			shutdownCtx, cancel := context.WithTimeout(ctx, cfg.HTTP.ShutdownTimeout)
			defer cancel()
			return server.Shutdown(shutdownCtx)
		},
	})
}

func startMetricsServer(lc fx.Lifecycle, cfg *config.Config, metrics *observability.Metrics, logger *observability.Logger) {
	if !cfg.Observability.Metrics.Enabled {
		return
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				logger.Info("starting metrics server", observability.Int("port", cfg.Observability.Metrics.Port))
				if err := observability.StartMetricsServer(cfg.Observability.Metrics, metrics); err != nil {
					logger.Error("metrics server error", observability.Error(err))
				}
			}()
			return nil
		},
	})
}
