package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret      string
	InternalSecret string

	ProductServiceURL      string
	InventoryServiceURL    string
	InventoryGRPCAddr      string
	NotificationServiceURL string

	RabbitMQURL          string
	OrderEventsExchange string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		AppPort: getEnv("APP_PORT", "8084"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "ecommerce"),
		DBPassword: getEnv("DB_PASSWORD", "secret"),
		DBName:     getEnv("DB_NAME", "orders_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret:      getEnv("JWT_SECRET", "secret"),
		InternalSecret: getEnv("INTERNAL_SECRET", "internal_secret"),

		ProductServiceURL:      getEnv("PRODUCT_SERVICE_URL", "http://product-service:8082"),
		InventoryServiceURL:    getEnv("INVENTORY_SERVICE_URL", "http://inventory-service:8083"),
		InventoryGRPCAddr:      getEnv("INVENTORY_GRPC_ADDR", "inventory-service:9093"),
		NotificationServiceURL: getEnv("NOTIFICATION_SERVICE_URL", "http://notification-service:8085"),

		RabbitMQURL:          getEnv("RABBITMQ_URL", "amqp://ecommerce:secret@rabbitmq:5672/"),
		OrderEventsExchange: getEnv("ORDER_EVENTS_EXCHANGE", "order.events"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}