package inventory

import (
	"ecommerce-monolith/internal/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *Handler, authService *auth.Service) {
	group := router.Group("/api/inventory")

	group.GET("", handler.List)
	group.GET("/:product_id", handler.GetByProductID)

	sellerOnly := group.Group("")
	sellerOnly.Use(auth.AuthMiddleware(authService))
	sellerOnly.Use(auth.RoleMiddleware("seller"))
	sellerOnly.GET("/seller/my-inventory", handler.ListMyInventory)
	sellerOnly.PUT("/:product_id", handler.UpdateQuantity)
	sellerOnly.POST("/:product_id/reserve", handler.Reserve)
	sellerOnly.POST("/:product_id/release", handler.Release)
}