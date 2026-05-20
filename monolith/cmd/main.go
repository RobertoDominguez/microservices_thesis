package main

import (
	"log"

	"ecommerce-monolith/internal/auth"
	"ecommerce-monolith/internal/config"
	"ecommerce-monolith/internal/database"
	"ecommerce-monolith/internal/inventory"
	"ecommerce-monolith/internal/models"
	"ecommerce-monolith/internal/notifications"
	"ecommerce-monolith/internal/orders"
	"ecommerce-monolith/internal/products"
	"ecommerce-monolith/internal/seeder"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg)

	err := db.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Inventory{},
		&models.Order{},
		&models.OrderItem{},
		&models.Notification{},
	)
	if err != nil {
		log.Fatalf("error running migrations: %v", err)
	}

	if cfg.RunSeed == "true" {
		seeder.RunSQLSeed(db, "migrations/001_seed_test_data.sql")
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "ecommerce-monolith",
		})
	})

	authService := auth.NewService(db, cfg)
	authHandler := auth.NewHandler(authService)
	auth.RegisterRoutes(router, authHandler, authService)

	productService := products.NewService(db)
	productHandler := products.NewHandler(productService)
	products.RegisterRoutes(router, productHandler, authService)

	inventoryService := inventory.NewService(db)
	inventoryHandler := inventory.NewHandler(inventoryService)
	inventory.RegisterRoutes(router, inventoryHandler, authService)

	orderService := orders.NewService(db, inventoryService)
	orderHandler := orders.NewHandler(orderService)
	orders.RegisterRoutes(router, orderHandler, authService)

	notificationService := notifications.NewService(db)
	notificationHandler := notifications.NewHandler(notificationService)
	notifications.RegisterRoutes(router, notificationHandler, authService)

	log.Printf("monolith running on port %s", cfg.AppPort)

	err = router.Run(":" + cfg.AppPort)
	if err != nil {
		log.Fatalf("error starting server: %v", err)
	}
}