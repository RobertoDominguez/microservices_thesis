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

	RabbitMQURL          string
	OrderEventsExchange string
	NotificationQueue   string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		AppPort: getEnv("APP_PORT", "8085"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "ecommerce"),
		DBPassword: getEnv("DB_PASSWORD", "secret"),
		DBName:     getEnv("DB_NAME", "notifications_db"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret:      getEnv("JWT_SECRET", "secret"),
		InternalSecret: getEnv("INTERNAL_SECRET", "internal_secret"),

		RabbitMQURL:          getEnv("RABBITMQ_URL", "amqp://ecommerce:secret@rabbitmq:5672/"),
		OrderEventsExchange: getEnv("ORDER_EVENTS_EXCHANGE", "order.events"),
		NotificationQueue:   getEnv("NOTIFICATION_QUEUE", "notification.order.events"),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}