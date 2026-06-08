package mqhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"pratice-test/domain/entity"
	"pratice-test/rabbitmq"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ESProductIndexer is the interface this handler depends on.
// The gateway implements it — the handler never imports the gateway directly,
// keeping the dependency pointing inward (toward the domain).
type ESProductIndexer interface {
	InsertProductToElasticsearch(ctx context.Context, p *entity.Product) error
	DeleteProductFromElasticsearch(ctx context.Context, productID int64) error
}

// ElasticIndexerHandler routes RabbitMQ product events to Elasticsearch.
type ElasticIndexerHandler struct {
	indexer ESProductIndexer
}

func NewElasticIndexerHandler(indexer ESProductIndexer) *ElasticIndexerHandler {
	return &ElasticIndexerHandler{indexer: indexer}
}

// Handle implements rabbitmq.MessageHandler.
// It deserialises the AMQP delivery body into a ProductEvent and dispatches
// to the appropriate indexer method.
func (h *ElasticIndexerHandler) Handle(ctx context.Context, msg amqp.Delivery) error {
	var event rabbitmq.ProductEvent
	if err := json.Unmarshal(msg.Body, &event); err != nil {
		return fmt.Errorf("unmarshal ProductEvent: %w", err)
	}

	log.Printf("[RabbitMQ] received event=%s product_id=%d", event.EventType, event.ProductID)

	switch event.EventType {
	case rabbitmq.EventProductCreated, rabbitmq.EventProductUpdated:
		if event.Product == nil {
			return fmt.Errorf("event %s missing product payload", event.EventType)
		}
		p := payloadToEntity(event.Product)
		if err := h.indexer.InsertProductToElasticsearch(ctx, p); err != nil {
			return fmt.Errorf("InsertProductToElasticsearch(%d): %w", event.ProductID, err)
		}
		log.Printf("[RabbitMQ] ES indexed product_id=%d", event.ProductID)

	case rabbitmq.EventProductDeleted:
		if err := h.indexer.DeleteProductFromElasticsearch(ctx, event.ProductID); err != nil {
			return fmt.Errorf("DeleteProductFromElasticsearch(%d): %w", event.ProductID, err)
		}
		log.Printf("[RabbitMQ] ES removed product_id=%d", event.ProductID)

	default:
		log.Printf("[RabbitMQ] unknown event_type=%q — skipping", event.EventType)
	}

	return nil
}

func payloadToEntity(p *rabbitmq.ProductPayload) *entity.Product {
	return &entity.Product{
		Id:              p.ID,
		SKU:             p.SKU,
		Name:            p.Name,
		TypeProductID:   p.TypeProductID,
		TypeProductName: p.TypeProductName,
		Description:     p.Description,
		Unit:            p.Unit,
		Stock:           p.Stock,
		Price:           p.Price,
	}
}
