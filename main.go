package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sms-app/api"
	"sms-app/auth"
	"sms-app/config"
	"sms-app/database"
	"sms-app/logger"
	"sms-app/monitoring"
	"sms-app/redis"
	"sms-app/sms"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	appLogger, err := logger.New(cfg.Logging.Level, cfg.Logging.Format)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer appLogger.Sync()

	appLogger.Info("Starting SMS API service")

	// Initialize database
	dbDSN := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User, cfg.Database.Password, cfg.Database.Host,
		cfg.Database.Port, cfg.Database.Name, cfg.Database.SSLMode)

	db, err := database.NewConnection(context.Background(), dbDSN, appLogger)
	if err != nil {
		appLogger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(context.Background(), db.Pool); err != nil {
		appLogger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Initialize Redis
	redisClient, err := redis.NewClient(
		cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB, appLogger)
	if err != nil {
		appLogger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.Expiry)

	// Initialize single SMPP provider
	smppConfig := sms.SMPPConfig{
		Host:       cfg.SMPP.Host,
		Port:       cfg.SMPP.Port,
		Username:   cfg.SMPP.Username,
		Password:   cfg.SMPP.Password,
		SystemType: cfg.SMPP.SystemType,
	}
	smppClient := sms.NewSMPPClient(smppConfig, appLogger)

	// Connect to SMPP
	if err := smppClient.Connect(context.Background()); err != nil {
		appLogger.Warn("Failed to connect to SMPP provider", zap.Error(err))
	} else {
		defer smppClient.Disconnect()
	}

	// Initialize services
	authService := auth.NewService(db.Pool, jwtManager, redisClient, appLogger)
	smsService := sms.NewService(db.Pool, redisClient, smppClient, appLogger)

	// Start SMS queue processor
	go func() {
		if err := smsService.ProcessSMSQueue(context.Background()); err != nil {
			appLogger.Error("SMS queue processor failed", zap.Error(err))
		}
	}()

	// Setup Gin router
	if cfg.Logging.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(api.CORSMiddleware())
	router.Use(api.LoggingMiddleware(appLogger))
	router.Use(monitoring.PrometheusMiddleware())

	// Setup routes
	api.SetupRoutes(router, authService, smsService, appLogger)

	// Setup Prometheus metrics
	if cfg.Prometheus.Enabled {
		monitoring.SetupPrometheusRoutes(router, cfg.Prometheus.Port, appLogger)
	}

	// Start HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		appLogger.Info("Starting HTTP server", 
			zap.String("host", cfg.Server.Host),
			zap.Int("port", cfg.Server.Port))
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		appLogger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	appLogger.Info("Server exited")
}
