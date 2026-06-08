package rabbitmq

import (
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// TopologyConfig defines the exchange and queue names for the product events topology.
type TopologyConfig struct {
	Exchange    string // main topic exchange
	ExchangeDLX string // dead-letter exchange (fanout)
	Queue       string // main consumer queue
	QueueDLQ    string // dead-letter queue for inspection / manual replay
}

// SetupTopology declares all exchanges, queues, and bindings required by the
// product event pipeline. It is idempotent — safe to call on every startup.
//
// Topology:
//
//	product_events (topic exchange)
//	  └── binding: "product.*" → product.sync.elasticsearch (durable, with DLX)
//
//	product_events.dlx (fanout exchange)
//	  └── product.sync.elasticsearch.dlq (durable)
//
// Messages that are nacked without requeue are routed to the DLQ via the DLX.
func SetupTopology(cm *ConnectionManager, cfg TopologyConfig) error {
	ch, err := cm.Channel()
	if err != nil {
		return fmt.Errorf("topology: open channel: %w", err)
	}
	defer ch.Close()

	// 1. Dead-letter exchange — fanout so all nacked messages land here.
	if err := ch.ExchangeDeclare(
		cfg.ExchangeDLX, "fanout",
		true,  // durable
		false, // auto-delete
		false, // internal
		false, // no-wait
		nil,
	); err != nil {
		return fmt.Errorf("topology: declare DLX %q: %w", cfg.ExchangeDLX, err)
	}

	// 2. Dead-letter queue — bound to DLX for manual inspection and replay.
	if _, err := ch.QueueDeclare(
		cfg.QueueDLQ, true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("topology: declare DLQ %q: %w", cfg.QueueDLQ, err)
	}
	if err := ch.QueueBind(cfg.QueueDLQ, "#", cfg.ExchangeDLX, false, nil); err != nil {
		return fmt.Errorf("topology: bind DLQ: %w", err)
	}

	// 3. Main topic exchange.
	if err := ch.ExchangeDeclare(
		cfg.Exchange, "topic",
		true, false, false, false, nil,
	); err != nil {
		return fmt.Errorf("topology: declare exchange %q: %w", cfg.Exchange, err)
	}

	// 4. Main consumer queue — dead-letters to DLX on nack without requeue.
	if _, err := ch.QueueDeclare(
		cfg.Queue, true, false, false, false,
		amqp.Table{"x-dead-letter-exchange": cfg.ExchangeDLX},
	); err != nil {
		return fmt.Errorf("topology: declare queue %q: %w", cfg.Queue, err)
	}

	// 5. Bind queue to exchange for all product.* routing keys.
	if err := ch.QueueBind(cfg.Queue, "product.*", cfg.Exchange, false, nil); err != nil {
		return fmt.Errorf("topology: bind queue %q: %w", cfg.Queue, err)
	}

	log.Printf("[RabbitMQ] Topology ready  exchange=%s  queue=%s  dlq=%s",
		cfg.Exchange, cfg.Queue, cfg.QueueDLQ)
	return nil
}
