package main

import (
	"log"
	"net"

	"inventory-service/internal/config"
	"inventory-service/internal/database"
	"inventory-service/internal/inventory"
	"inventory-service/internal/models"
	inventorypb "inventory-service/internal/pb"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg)

	if err := db.AutoMigrate(&models.Inventory{}); err != nil {
		log.Fatalf("error running migrations: %v", err)
	}

	inventoryService := inventory.NewService(db)

	go startGRPCServer(cfg, inventoryService)

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "inventory-service",
		})
	})

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	inventoryHandler := inventory.NewHandler(inventoryService)
	inventory.RegisterRoutes(router, inventoryHandler, cfg)

	log.Printf("inventory-service HTTP running on port %s", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("error starting inventory-service HTTP: %v", err)
	}
}

func startGRPCServer(cfg config.Config, inventoryService *inventory.Service) {
	listener, err := net.Listen("tcp", ":"+cfg.AppGRPCPort)
	if err != nil {
		log.Fatalf("failed to listen gRPC port %s: %v", cfg.AppGRPCPort, err)
	}

	server := grpc.NewServer()
	inventorypb.RegisterInventoryServiceServer(server, inventory.NewGRPCServer(inventoryService))

	log.Printf("inventory-service gRPC running on port %s", cfg.AppGRPCPort)

	if err := server.Serve(listener); err != nil {
		log.Fatalf("failed to serve gRPC: %v", err)
	}
}