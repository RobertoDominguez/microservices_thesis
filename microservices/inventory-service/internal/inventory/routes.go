package inventory

import (
	"inventory-service/internal/auth"
	"inventory-service/internal/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *Handler, cfg config.Config) {
	group := router.Group("/api/inventory")

	group.GET("", handler.List)
	group.GET("/seller/my-inventory", auth.AuthMiddleware(cfg), auth.RoleMiddleware("seller"), handler.ListMyInventory)
	group.GET("/:product_id", handler.GetByProductID)

	sellerOnly := group.Group("")
	sellerOnly.Use(auth.AuthMiddleware(cfg))
	sellerOnly.Use(auth.RoleMiddleware("seller"))
	sellerOnly.PUT("/:product_id", handler.UpdateQuantity)
	sellerOnly.POST("/:product_id/reserve", handler.ReserveBySeller)
	sellerOnly.POST("/:product_id/release", handler.ReleaseBySeller)

	internal := router.Group("/internal/inventory")
	internal.Use(auth.InternalMiddleware(cfg))
	internal.POST("", handler.CreateInternal)
	internal.POST("/:product_id/reserve", handler.ReserveInternal)
	internal.POST("/:product_id/release", handler.ReleaseInternal)
	internal.POST("/:product_id/commit", handler.CommitInternal)
}