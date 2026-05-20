package notifications

import (
	"notification-service/internal/auth"
	"notification-service/internal/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *Handler, cfg config.Config) {
	group := router.Group("/api/notifications")
	group.Use(auth.AuthMiddleware(cfg))

	group.GET("", handler.List)
	group.GET("/:id", handler.GetByID)
	group.PUT("/:id/read", handler.MarkAsRead)
	group.PUT("/read-all", handler.MarkAllAsRead)

	internal := router.Group("/internal/notifications")
	internal.Use(auth.InternalMiddleware(cfg))
	internal.POST("", handler.CreateInternal)
}