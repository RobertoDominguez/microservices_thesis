package orders

import (
	"ecommerce-monolith/internal/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *Handler, authService *auth.Service) {
	group := router.Group("/api/orders")
	group.Use(auth.AuthMiddleware(authService))
	group.Use(auth.RoleMiddleware("customer"))

	group.POST("", handler.Create)
	group.GET("", handler.List)
	group.GET("/:id", handler.GetByID)
	group.PUT("/:id/complete", handler.Complete)
	group.PUT("/:id/cancel", handler.Cancel)
}