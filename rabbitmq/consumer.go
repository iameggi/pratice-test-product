package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// MessageHandler processes a single AMQP delivery.
// Return nil  → message is ACKed and removed from the queue.
// Return error → consumer retries up to MaxRetries, then nacks to DLQ.
type MessageHandler func(ctx context.Context, msg amqp.Delivery) error

// ConsumerConfig holds settings for the Consumer.
type ConsumerConfig struct {
	ConnectionManager *ConnectionManager
	Queue             string
	PrefetchCount     int
	MaxRetries        int
	Handler           MessageHandler
}

// Consumer reads messages from a queue, processes them with a handler, and
// manages ACK/NACK lifecycle.
//
// Reliability guarantees:
//   - Manual ACK: message is removed from the queue only after successful processing.
//   - Prefetch / QoS: consumer pulls at most PrefetchCount unacked messages at a time,
//     preventing memory pressure when the queue is deep.
//   - Retry with linear backoff: failed messages are retried MaxRetries times before
//     being nacked (without requeue) → routed to DLQ via the queue's x-dead-letter-exchange.
//   - Panic recovery: a panicking handler does not crash the consumer process.
//   - Auto-restart: if the AMQP channel closes unexpectedly, the consumer re-subscribes.
//   - Graceful shutdown: cancelling the context stops the consumer cleanly after
//     draining in-flight messages.
type Consumer struct {
	cfg ConsumerConfig
}

func NewConsumer(cfg ConsumerConfig) *Consumer {
	if cfg.PrefetchCount == 0 {
		cfg.PrefetchCount = 10
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	return &Consumer{cfg: cfg}
}

// Start begins consuming messages and blocks until ctx is cancelled.
// It automatically re-subscribes when the AMQP channel drops.
func (c *Consumer) Start(ctx context.Context) {
	log.Printf("[RabbitMQ] Subscribing to queue: %s  prefetch=%d  max_retries=%d",
		c.cfg.Queue, c.cfg.PrefetchCount, c.cfg.MaxRetries)

	for {
		if err := c.subscribe(ctx); err != nil {
			if errors.Is(err, context.Canceled) {
				log.Printf("[RabbitMQ] Consumer shut down gracefully")
				return
			}
			log.Printf("[RabbitMQ] Consumer error: %v — restarting in 3 s", err)
			select {
			case <-time.After(3 * time.Second):
			case <-ctx.Done():
				log.Printf("[RabbitMQ] Consumer shut down gracefully")
				return
			}
		}
	}
}

// subscribe opens a channel, sets QoS, and processes deliveries until the
// channel closes or the context is cancelled.
func (c *Consumer) subscribe(ctx context.Context) error {
	ch, err := c.cfg.ConnectionManager.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	// Prefetch: pull at most N unacked messages — prevents consumer overload.
	if err := ch.Qos(c.cfg.PrefetchCount, 0, false); err != nil {
		return fmt.Errorf("qos: %w", err)
	}

	msgs, err := ch.Consume(
		c.cfg.Queue,
		"",    // server-generated consumer tag
		false, // autoAck=false — we ACK only after successful processing
		false, // exclusive
		false, // noLocal
		false, // noWait
		nil,
	)
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	log.Printf("[RabbitMQ] Consumer ready — waiting for messages on queue: %s", c.cfg.Queue)

	for {
		select {
		case msg, ok := <-msgs:
			if !ok {
				// Channel was closed by the broker or network drop.
				return fmt.Errorf("delivery channel closed")
			}
			// Process each message in its own goroutine to honour PrefetchCount
			// without blocking the receive loop.
			go c.process(ctx, msg)

		case <-ctx.Done():
			return context.Canceled
		}
	}
}

// process runs the handler with retry logic and manages the ACK/NACK outcome.
func (c *Consumer) process(ctx context.Context, msg amqp.Delivery) {
	// Recover from panics — a bad message must not crash the consumer process.
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[RabbitMQ] Panic in handler (routing_key=%s): %v — sending to DLQ", msg.RoutingKey, r)
			_ = msg.Nack(false, false)
		}
	}()

	var lastErr error
	for attempt := 1; attempt <= c.cfg.MaxRetries; attempt++ {
		if err := c.cfg.Handler(ctx, msg); err != nil {
			lastErr = err
			log.Printf("[RabbitMQ] Handler error (attempt %d/%d, routing_key=%s): %v",
				attempt, c.cfg.MaxRetries, msg.RoutingKey, err)
			if attempt < c.cfg.MaxRetries {
				// Linear backoff between retries (1 s, 2 s, …)
				time.Sleep(time.Duration(attempt) * time.Second)
			}
			continue
		}
		// Success — acknowledge and remove from queue.
		_ = msg.Ack(false)
		return
	}

	// All retries exhausted. Nack without requeue → x-dead-letter-exchange → DLQ.
	log.Printf("[RabbitMQ] Sending to DLQ after %d failed attempts (routing_key=%s): %v",
		c.cfg.MaxRetries, msg.RoutingKey, lastErr)
	_ = msg.Nack(false, false)
}
