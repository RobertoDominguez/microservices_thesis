package products

import (
	"product-service/internal/auth"
	"product-service/internal/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, handler *Handler, cfg config.Config) {
	group := router.Group("/api/products")

	group.GET("", handler.List)
	group.GET("/:id", handler.GetByID)

	sellerOnly := group.Group("")
	sellerOnly.Use(auth.AuthMiddleware(cfg))
	sellerOnly.Use(auth.RoleMiddleware("seller"))
	sellerOnly.GET("/seller/my-products", handler.ListMyProducts)
	sellerOnly.POST("", handler.Create)
	sellerOnly.PUT("/:id", handler.Update)
	sellerOnly.DELETE("/:id", handler.Delete)
}