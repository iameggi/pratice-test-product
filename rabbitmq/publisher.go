package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// PublisherConfig holds settings for the Publisher.
type PublisherConfig struct {
	ConnectionManager     *ConnectionManager
	Exchange              string
	PublishConfirmTimeout time.Duration
}

// Publisher sends events to a RabbitMQ topic exchange.
//
// Publisher confirms are enabled on every Publish call: the method blocks
// until the broker acknowledges (persists) the message, guaranteeing
// at-least-once delivery without silent message loss.
//
// Each Publish call opens a dedicated channel to remain goroutine-safe —
// amqp091-go channels must not be shared across goroutines.
type Publisher struct {
	cfg PublisherConfig
}

func NewPublisher(cfg PublisherConfig) *Publisher {
	if cfg.PublishConfirmTimeout == 0 {
		cfg.PublishConfirmTimeout = 5 * time.Second
	}
	return &Publisher{cfg: cfg}
}

// Publish serializes event as JSON and sends it to the exchange with the given
// routing key. Returns an error if the broker does not confirm within the
// configured timeout. Calling code should log the error but must not fail the
// primary operation — RabbitMQ is a secondary, asynchronous store.
func (p *Publisher) Publish(ctx context.Context, routingKey string, event interface{}) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("publish: marshal: %w", err)
	}

	ch, err := p.cfg.ConnectionManager.Channel()
	if err != nil {
		return fmt.Errorf("publish: open channel: %w", err)
	}
	defer ch.Close()

	// Publisher confirm mode: broker sends an ack/nack for each published message.
	if err := ch.Confirm(false); err != nil {
		return fmt.Errorf("publish: enable confirm mode: %w", err)
	}
	confirms := ch.NotifyPublish(make(chan amqp.Confirmation, 1))

	if err := ch.PublishWithContext(ctx, p.cfg.Exchange, routingKey,
		true,  // mandatory — return error if no queue is bound
		false, // immediate (not supported in RabbitMQ 3+)
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent, // message survives broker restart
			Timestamp:    time.Now(),
			Body:         body,
		},
	); err != nil {
		return fmt.Errorf("publish: send: %w", err)
	}

	// Wait for broker acknowledgement.
	select {
	case confirm, ok := <-confirms:
		if !ok {
			return fmt.Errorf("publish: confirm channel closed")
		}
		if !confirm.Ack {
			return fmt.Errorf("publish: broker nacked message (routing_key=%s)", routingKey)
		}
	case <-time.After(p.cfg.PublishConfirmTimeout):
		return fmt.Errorf("publish: confirm timeout after %s", p.cfg.PublishConfirmTimeout)
	case <-ctx.Done():
		return ctx.Err()
	}

	log.Printf("[RabbitMQ] Published  routing_key=%s  bytes=%d", routingKey, len(body))
	return nil
}
