package events

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type Publisher struct {
	conn         *amqp091.Connection
	channel      *amqp091.Channel
	exchangeName string
}

type OrderEvent struct {
	EventType string    `json:"event_type"`
	OrderID   uint      `json:"order_id"`
	UserID    uint      `json:"user_id"`
	Status    string    `json:"status"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func NewPublisher(rabbitMQURL string, exchangeName string) (*Publisher, error) {
	var conn *amqp091.Connection
	var err error

	for attempt := 1; attempt <= 15; attempt++ {
		conn, err = amqp091.Dial(rabbitMQURL)
		if err == nil {
			log.Printf("connected to RabbitMQ after %d attempt(s)", attempt)
			break
		}

		log.Printf("RabbitMQ not ready, attempt %d/15: %v", attempt, err)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("could not connect to RabbitMQ after retries: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	err = ch.ExchangeDeclare(
		exchangeName,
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
		return nil, err
	}

	return &Publisher{
		conn:         conn,
		channel:      ch,
		exchangeName: exchangeName,
	}, nil
}

func (p *Publisher) PublishOrderEvent(event OrderEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}

	routingKey := "order." + event.EventType

	err = p.channel.Publish(
		p.exchangeName,
		routingKey,
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp091.Persistent,
			Body:         body,
		},
	)

	if err != nil {
		return err
	}

	log.Printf("published event: %s order_id=%d", event.EventType, event.OrderID)

	return nil
}

func (p *Publisher) Close() {
	if p.channel != nil {
		_ = p.channel.Close()
	}

	if p.conn != nil {
		_ = p.conn.Close()
	}
}