package transport

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(orderTransport *OrderTransport) *gin.Engine {
	router := gin.Default()

	api := router.Group("/orders")
	{
		api.POST("/", orderTransport.CreateOrder)
		api.GET("/:id", orderTransport.GetOrder)
		api.POST("/:id/pay", orderTransport.PayOrder)
		api.POST("/:id/cancel", orderTransport.CancelOrder)
	}

	router.GET("/health", HealthCheck)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}

// HealthCheck godoc
// @Summary      Health check
// @Description  Returns service health status.
// @Tags         system
// @Produce      json
// @Success      200 {object} HealthResponse
// @Router       /health [get]
func HealthCheck(c *gin.Context) {
	c.JSON(200, HealthResponse{Status: "ok"})
}
