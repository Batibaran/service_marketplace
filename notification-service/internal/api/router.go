// Package api provides HTTP routing configuration for the notification service.
package api

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRouter configures and returns a Gin router with all notification service endpoints.
func SetupRouter(handler *NotificationHandler) *gin.Engine {
	r := gin.Default()

	r.POST("/notifications", handler.CreateNotification)
	r.GET("/notifications/:provider_id", handler.GetNotifications)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
