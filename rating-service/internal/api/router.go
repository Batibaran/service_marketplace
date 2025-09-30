// Package api provides HTTP routing configuration for the rating service.
package api

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRouter configures and returns a Gin router with all rating service endpoints.
func SetupRouter(handler *RatingHandler) *gin.Engine {
	r := gin.Default()

	r.POST("/ratings", handler.CreateRating)
	r.GET("/ratings/:provider_id", handler.GetAverageRating)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
