package main

import (
	"log"

	"product-service/internal/cache"
	inventoryclient "product-service/internal/clients/inventory"
	"product-service/internal/config"
	"product-service/internal/database"
	"product-service/internal/models"
	"product-service/internal/products"
	"product-service/internal/search"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg)

	if err := db.AutoMigrate(&models.Product{}); err != nil {
		log.Fatalf("error running migrations: %v", err)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "product-service",
		})
	})

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	redisCache := cache.NewRedisCache(cfg)

	elasticsearchClient, err := search.NewElasticsearchClient(cfg)
	if err != nil {
		log.Printf("elasticsearch unavailable: %v", err)
		elasticsearchClient = nil
	}

	inventoryClient := inventoryclient.NewClient(cfg.InventoryServiceURL, cfg.InternalSecret)

	productService := products.NewService(db, inventoryClient, redisCache, elasticsearchClient)
	productHandler := products.NewHandler(productService)
	products.RegisterRoutes(router, productHandler, cfg)

	log.Printf("product-service running on port %s", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("error starting product-service: %v", err)
	}
}