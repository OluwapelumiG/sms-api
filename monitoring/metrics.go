package monitoring

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

var (
	// HTTP metrics
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status_code"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	// SMS metrics
	smsSentTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "sms_sent_total",
			Help: "Total number of SMS sent",
		},
		[]string{"status"},
	)

	smsQueueSize = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "sms_queue_size",
			Help: "Current size of SMS queue",
		},
	)

	// Database metrics
	dbConnectionsActive = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "db_connections_active",
			Help: "Number of active database connections",
		},
	)

	// Redis metrics
	redisOperationsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "redis_operations_total",
			Help: "Total number of Redis operations",
		},
		[]string{"operation", "status"},
	)
)

func init() {
	prometheus.MustRegister(
		httpRequestsTotal,
		httpRequestDuration,
		smsSentTotal,
		smsQueueSize,
		dbConnectionsActive,
		redisOperationsTotal,
	)
}

// PrometheusMiddleware creates a middleware for Prometheus metrics
func PrometheusMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start).Seconds()
		status := c.Writer.Status()

		httpRequestsTotal.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
			string(rune(status)),
		).Inc()

		httpRequestDuration.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
		).Observe(duration)
	}
}

// SetupPrometheusRoutes sets up Prometheus metrics endpoint
func SetupPrometheusRoutes(router *gin.Engine, port int, logger *zap.Logger) {
	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Start metrics server
	go func() {
		server := &http.Server{
			Addr:    ":" + string(rune(port)),
			Handler: promhttp.Handler(),
		}

		logger.Info("Prometheus metrics server started", zap.Int("port", port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Prometheus metrics server failed", zap.Error(err))
		}
	}()
}

// SMS metrics helpers
func IncrementSMSSent(status string) {
	smsSentTotal.WithLabelValues(status).Inc()
}

func SetSMSQueueSize(size float64) {
	smsQueueSize.Set(size)
}

func IncrementRedisOperation(operation, status string) {
	redisOperationsTotal.WithLabelValues(operation, status).Inc()
}

func SetDBConnectionsActive(count float64) {
	dbConnectionsActive.Set(count)
}
