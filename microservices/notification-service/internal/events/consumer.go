package events

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"notification-service/internal/notifications"

	"github.com/rabbitmq/amqp091-go"
)

type Consumer struct {
	rabbitMQURL   string
	exchangeName string
	queueName    string
	service      *notifications.Service
}

type OrderEvent struct {
	EventType string    `json:"event_type"`
	OrderID   uint      `json:"order_id"`
	UserID    uint      `json:"user_id"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func NewConsumer(
	rabbitMQURL string,
	exchangeName string,
	queueName string,
	service *notifications.Service,
) *Consumer {
	return &Consumer{
		rabbitMQURL:   rabbitMQURL,
		exchangeName: exchangeName,
		queueName:    queueName,
		service:      service,
	}
}

func (c *Consumer) Start() error {
	var conn *amqp091.Connection
	var err error

	for attempt := 1; attempt <= 15; attempt++ {
		conn, err = amqp091.Dial(c.rabbitMQURL)
		if err == nil {
			log.Printf("connected to RabbitMQ after %d attempt(s)", attempt)
			break
		}

		log.Printf("RabbitMQ not ready, attempt %d/15: %v", attempt, err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		return fmt.Errorf("could not connect to RabbitMQ after retries: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}

	err = ch.ExchangeDeclare(
		c.exchangeName,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	queue, err := ch.QueueDeclare(
		c.queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	err = ch.QueueBind(
		queue.Name,
		"order.*",
		c.exchangeName,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	messages, err := ch.Consume(
		queue.Name,
		"notification-service",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	log.Println("notification-service consuming order events")

	go func() {
		for msg := range messages {
			var event OrderEvent

			if err := json.Unmarshal(msg.Body, &event); err != nil {
				log.Printf("invalid event payload: %v", err)
				_ = msg.Nack(false, false)
				continue
			}

			_, err := c.service.Create(notifications.CreateNotificationInput{
				UserID:  event.UserID,
				Type:    "Order" + capitalize(event.EventType),
				Message: event.Message,
			})

			if err != nil {
				log.Printf("could not create notification: %v", err)
				_ = msg.Nack(false, true)
				continue
			}

			log.Printf("notification created from event: %s order_id=%d", event.EventType, event.OrderID)

			_ = msg.Ack(false)
		}
	}()

	return nil
}

func capitalize(value string) string {
	if value == "" {
		return value
	}

	return strings.ToUpper(value[:1]) + value[1:]
}