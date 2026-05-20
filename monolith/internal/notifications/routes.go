package notifications

import (
	"ecommerce-monolith/internal/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *Handler, authService *auth.Service) {
	group := router.Group("/api/notifications")
	group.Use(auth.AuthMiddleware(authService))

	group.GET("", handler.List)
	group.GET("/:id", handler.GetByID)
	group.PUT("/:id/read", handler.MarkAsRead)
	group.PUT("/read-all", handler.MarkAllAsRead)
}