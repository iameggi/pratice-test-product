package rabbitmq

import "time"

// Exchange and queue names used across publisher, consumer, and topology setup.
const (
	ExchangeProductEvents = "product_events"
	ExchangeProductDLX    = "product_events.dlx"
	QueueProductElastic   = "product.sync.elasticsearch"
	QueueProductDLQ       = "product.sync.elasticsearch.dlq"

	RoutingKeyProductCreated = "product.created"
	RoutingKeyProductUpdated = "product.updated"
	RoutingKeyProductDeleted = "product.deleted"
)

// EventType identifies the action that triggered this event.
type EventType string

const (
	EventProductCreated EventType = "product.created"
	EventProductUpdated EventType = "product.updated"
	EventProductDeleted EventType = "product.deleted"
)

// ProductEvent is the message payload published to RabbitMQ for every product
// write operation. The full payload is embedded so consumers never need to
// re-fetch data from MySQL — events are self-contained.
type ProductEvent struct {
	EventType  EventType      `json:"event_type"`
	OccurredAt time.Time      `json:"occurred_at"`
	ProductID  int64          `json:"product_id"`
	Product    *ProductPayload `json:"product,omitempty"` // nil for delete events
}

// ProductPayload carries all product fields needed to build an ES document.
type ProductPayload struct {
	ID              int64   `json:"id"`
	SKU             string  `json:"sku"`
	Name            string  `json:"name"`
	TypeProductID   int64   `json:"type_product_id"`
	TypeProductName string  `json:"type_product_name"`
	Description     string  `json:"description"`
	Unit            string  `json:"unit"`
	Stock           int64   `json:"stock"`
	Price           float64 `json:"price"`
}
