package main

import (
	"log"

	inventoryclient "order-service/internal/clients/inventorygrpc"
	productclient "order-service/internal/clients/products"
	"order-service/internal/config"
	"order-service/internal/database"
	"order-service/internal/events"
	"order-service/internal/models"
	"order-service/internal/orders"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg)

	if err := db.AutoMigrate(&models.Order{}, &models.OrderItem{}); err != nil {
		log.Fatalf("error running migrations: %v", err)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "order-service",
		})
	})

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	productClient := productclient.NewClient(cfg.ProductServiceURL)
	inventoryClient, err := inventoryclient.NewClient(cfg.InventoryGRPCAddr)
	if err != nil {
		log.Fatalf("error connecting to inventory gRPC service: %v", err)
	}
	defer inventoryClient.Close()

	eventPublisher, err := events.NewPublisher(cfg.RabbitMQURL, cfg.OrderEventsExchange)
	if err != nil {
		log.Fatalf("error connecting to RabbitMQ: %v", err)
	}
	defer eventPublisher.Close()

	orderService := orders.NewService(db, productClient, inventoryClient, eventPublisher)
	orderHandler := orders.NewHandler(orderService)
	orders.RegisterRoutes(router, orderHandler, cfg)

	log.Printf("order-service running on port %s", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("error starting order-service: %v", err)
	}
}