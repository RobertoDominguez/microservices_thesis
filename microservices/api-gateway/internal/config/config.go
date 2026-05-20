package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	AuthServiceURL         string
	ProductServiceURL      string
	InventoryServiceURL    string
	OrderServiceURL        string
	NotificationServiceURL string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		AppPort: getEnv("APP_PORT", "8080"),

		AuthServiceURL:         getEnv("AUTH_SERVICE_URL", "http://auth-service:8081"),
		ProductServiceURL:      getEnv("PRODUCT_SERVICE_URL", "http://product-service:8082"),
		InventoryServiceURL:    getEnv("INVENTORY_SERVICE_URL", "http://inventory-service:8083"),
		OrderServiceURL:        getEnv("ORDER_SERVICE_URL", "http://order-service:8084"),
		NotificationServiceURL: getEnv("NOTIFICATION_SERVICE_URL", "http://notification-service:8085"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}