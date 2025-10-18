package api

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"sms-app/auth"
	"sms-app/sms"
)

func SetupRoutes(router *gin.Engine, authService *auth.Service, smsService *sms.Service, logger *zap.Logger) {
	handlers := NewHandlers(authService, smsService, logger)

	// Health check (no auth required)
	router.GET("/health", handlers.HealthCheck)

	// Auth routes (no auth required)
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", handlers.Register)
		authGroup.POST("/login", handlers.Login)
	}

	// Protected routes
	api := router.Group("/api/v1")
	api.Use(AuthMiddleware(authService, logger))
	{
		// Auth
		api.POST("/logout", handlers.Logout)

		// SMS
		smsGroup := api.Group("/sms")
		{
			smsGroup.POST("/send", handlers.SendSMS)
			smsGroup.GET("/", handlers.GetSMSList)
		}
	}
}
