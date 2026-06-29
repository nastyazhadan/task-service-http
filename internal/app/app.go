package app

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	goredis "github.com/redis/go-redis/v9"
	"go.uber.org/fx"
	"golang.org/x/crypto/bcrypt"

	"github.com/nastyazhadan/task-service/internal/auth"
	"github.com/nastyazhadan/task-service/internal/client"
	"github.com/nastyazhadan/task-service/internal/config"
	mysqlinfra "github.com/nastyazhadan/task-service/internal/infrastructure/mysql"
	redisinfra "github.com/nastyazhadan/task-service/internal/infrastructure/redis"
	"github.com/nastyazhadan/task-service/internal/metrics"
	"github.com/nastyazhadan/task-service/internal/service"
	httptransport "github.com/nastyazhadan/task-service/internal/transport/handler"
)

const (
	serviceName = "task-service"
	configEnv   = "APP_CONFIG_PATH"
)

func New() *fx.App {
	return fx.New(Module)
}

var Module = fx.Module(serviceName,
	fx.Provide(
		NewLogger,
		NewConfig,
		NewDB,
		NewRedisClient,
		NewJWTManager,
		NewPasswordHasher,
		fx.Annotate(NewEmailClient, fx.As(new(service.EmailClient))),
		fx.Annotate(mysqlinfra.NewUserRepository, fx.As(new(service.UserRepository))),
		fx.Annotate(mysqlinfra.NewTeamRepository, fx.As(new(service.TeamRepository))),
		fx.Annotate(mysqlinfra.NewTaskRepository, fx.As(new(service.TaskRepository))),
		fx.Annotate(mysqlinfra.NewReportRepository, fx.As(new(service.ReportRepository))),
		fx.Annotate(NewTaskCache, fx.As(new(service.TaskCache))),
		NewRateLimiter,
		service.NewAuthService,
		service.NewTeamService,
		service.NewTaskService,
		service.NewReportService,
		NewPrometheusRegistry,
		NewHTTPMetrics,
		NewRouter,
		fx.Annotate(NewAPIServer, fx.ResultTags(`name:"api_server"`)),
		fx.Annotate(NewMetricsServer, fx.ResultTags(`name:"metrics_server"`)),
	),
	fx.Invoke(RegisterHTTPServers),
)

func NewLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

func NewConfig() (config.Config, error) {
	return config.Load(os.Getenv(configEnv))
}

func NewDB(lifeCycle fx.Lifecycle, cfg config.Config, logger *slog.Logger) (*sql.DB, error) {
	db, err := mysqlinfra.NewDB(context.Background(), cfg.MySQL)
	if err != nil {
		return nil, err
	}

	lifeCycle.Append(fx.Hook{
		OnStop: func(context.Context) error {
			logger.Info("closing mysql connection")
			return db.Close()
		},
	})

	return db, nil
}

func NewRedisClient(lifeCycle fx.Lifecycle, cfg config.Config, logger *slog.Logger) (*goredis.Client, error) {
	redisClient, err := redisinfra.NewClient(context.Background(), cfg.Redis)
	if err != nil {
		return nil, err
	}

	lifeCycle.Append(fx.Hook{
		OnStop: func(context.Context) error {
			logger.Info("closing redis connection")
			return redisClient.Close()
		},
	})

	return redisClient, nil
}

func NewJWTManager(cfg config.Config) *auth.Manager {
	return auth.NewManager(cfg.JWT.Secret, cfg.JWT.AccessTTL)
}

func NewPasswordHasher() service.PasswordHasher {
	return service.NewBcryptHasher(bcrypt.DefaultCost)
}

func NewEmailClient(cfg config.Config, logger *slog.Logger) *client.MockClient {
	return client.NewMockClient(cfg.Email.Timeout, cfg.Email.FailureThreshold, cfg.Email.OpenTimeout, logger)
}

func NewTaskCache(client *goredis.Client, cfg config.Config) *redisinfra.TaskCache {
	return redisinfra.NewTaskCache(client, cfg.Redis.TaskCacheTTL)
}

func NewRateLimiter(client *goredis.Client, cfg config.Config) *redisinfra.RateLimiter {
	return redisinfra.NewRateLimiter(client, cfg.RateLimit.RequestsPerMinute)
}

func NewPrometheusRegistry() *prometheus.Registry {
	return prometheus.NewRegistry()
}

func NewHTTPMetrics(registry *prometheus.Registry) *metrics.HTTPMetrics {
	return metrics.NewHTTPMetrics(registry)
}

func NewRouter(
	authService *service.AuthService,
	teamService *service.TeamService,
	taskService *service.TaskService,
	jwtManager *auth.Manager,
	rateLimiter *redisinfra.RateLimiter,
	httpMetrics *metrics.HTTPMetrics,
) http.Handler {
	return httptransport.NewRouter(httptransport.RouterDeps{
		AuthService: authService,
		TeamService: teamService,
		TaskService: taskService,
		JWT:         jwtManager,
		RateLimiter: rateLimiter,
		Metrics:     httpMetrics,
	})
}

func NewAPIServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:         cfg.Server.Address,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		Handler:      handler,
	}
}

func NewMetricsServer(cfg config.Config, logger *slog.Logger, registry *prometheus.Registry) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("ok"))
		if err != nil {
			logger.Error("metrics server is not ready")
		}
	})

	return &http.Server{
		Addr:    cfg.Server.MetricsAddress,
		Handler: mux,
	}
}

type HTTPServerParams struct {
	fx.In
	Lifecycle     fx.Lifecycle
	Shutdowner    fx.Shutdowner
	Logger        *slog.Logger
	Config        config.Config
	APIServer     *http.Server `name:"api_server"`
	MetricsServer *http.Server `name:"metrics_server"`
}

func RegisterHTTPServers(params HTTPServerParams) {
	params.Lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go serveHTTP(params.Shutdowner, params.Logger, "api", params.APIServer)
			go serveHTTP(params.Shutdowner, params.Logger, "metrics", params.MetricsServer)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			shutdownCtx := ctx
			cancel := func() {}
			if params.Config.Server.ShutdownTimeout > 0 {
				shutdownCtx, cancel = context.WithTimeout(ctx, params.Config.Server.ShutdownTimeout)
			}
			defer cancel()

			apiErr := params.APIServer.Shutdown(shutdownCtx)
			metricsErr := params.MetricsServer.Shutdown(shutdownCtx)
			return errors.Join(apiErr, metricsErr)
		},
	})
}

func serveHTTP(shutdowner fx.Shutdowner, logger *slog.Logger, name string, server *http.Server) {
	logger.Info("http server started", slog.String("name", name), slog.String("address", server.Addr))

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("http server failed", slog.String("name", name), slog.String("error", err.Error()))
		err = shutdowner.Shutdown()
		if err != nil {
			logger.Error("http server shutdown error")
		}
	}
}
