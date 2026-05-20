package main

import (
	"log"

	"notification-service/internal/config"
	"notification-service/internal/database"
	"notification-service/internal/models"
	"notification-service/internal/notifications"
	"notification-service/internal/events"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg)

	if err := db.AutoMigrate(&models.Notification{}); err != nil {
		log.Fatalf("error running migrations: %v", err)
	}

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "notification-service",
		})
	})

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	notificationService := notifications.NewService(db)

	consumer := events.NewConsumer(
		cfg.RabbitMQURL,
		cfg.OrderEventsExchange,
		cfg.NotificationQueue,
		notificationService,
	)

	if err := consumer.Start(); err != nil {
		log.Fatalf("error starting RabbitMQ consumer: %v", err)
	}

	notificationHandler := notifications.NewHandler(notificationService)
	notifications.RegisterRoutes(router, notificationHandler, cfg)

	log.Printf("notification-service running on port %s", cfg.AppPort)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("error starting notification-service: %v", err)
	}
}