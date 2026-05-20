package main

import (
	"log"

	"api-gateway/internal/config"
	"api-gateway/internal/proxy"

	"github.com/gin-gonic/gin"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "api-gateway",
		})
	})

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	authProxy := proxy.NewReverseProxy(cfg.AuthServiceURL)
	productProxy := proxy.NewReverseProxy(cfg.ProductServiceURL)
	inventoryProxy := proxy.NewReverseProxy(cfg.InventoryServiceURL)
	orderProxy := proxy.NewReverseProxy(cfg.OrderServiceURL)
	notificationProxy := proxy.NewReverseProxy(cfg.NotificationServiceURL)

	router.Any("/api/auth/*path", authProxy.Handler(""))

	router.Any("/api/products", productProxy.Handler(""))
	router.Any("/api/products/*path", productProxy.Handler(""))

	router.Any("/api/inventory", inventoryProxy.Handler(""))
	router.Any("/api/inventory/*path", inventoryProxy.Handler(""))

	router.Any("/api/orders", orderProxy.Handler(""))
	router.Any("/api/orders/*path", orderProxy.Handler(""))

	router.Any("/api/notifications", notificationProxy.Handler(""))
	router.Any("/api/notifications/*path", notificationProxy.Handler(""))

	log.Printf("api-gateway running on port %s", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("error starting api-gateway: %v", err)
	}
}