package orders

import (
	"order-service/internal/auth"
	"order-service/internal/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *Handler, cfg config.Config) {
	group := router.Group("/api/orders")
	group.Use(auth.AuthMiddleware(cfg))
	group.Use(auth.RoleMiddleware("customer"))

	group.POST("", handler.Create)
	group.GET("", handler.List)
	group.GET("/:id", handler.GetByID)
	group.PUT("/:id/complete", handler.Complete)
	group.PUT("/:id/cancel", handler.Cancel)
}