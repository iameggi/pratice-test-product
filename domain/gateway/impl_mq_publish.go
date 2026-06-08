package gateway

import (
	"context"
	"pratice-test/domain/entity"
	"pratice-test/pkg/logger"
	"pratice-test/rabbitmq"
	"time"
)

// syncToSearch dispatches a product write event to Elasticsearch.
// When the RabbitMQ publisher is available it publishes asynchronously (preferred).
// When MQ is not configured it falls back to a direct synchronous ES write.
func (g *Gateway) syncToSearch(ctx context.Context, p *entity.Product, isUpdate bool) {
	if g.publisher != nil {
		g.publishProductEvent(ctx, p, isUpdate)
		return
	}
	if err := g.InsertProductToElasticsearch(ctx, p); err != nil {
		logger.Error(ctx, "direct ES sync failed", err, "product_id", p.Id)
	}
}

// syncDeleteFromSearch dispatches a product delete event to Elasticsearch.
// Falls back to direct ES delete when MQ is not configured.
func (g *Gateway) syncDeleteFromSearch(ctx context.Context, id int64) {
	if g.publisher != nil {
		g.publishDeleteEvent(ctx, id)
		return
	}
	if err := g.DeleteProductFromElasticsearch(ctx, id); err != nil {
		logger.Error(ctx, "direct ES delete failed", err, "product_id", id)
	}
}

// publishProductEvent publishes a product.created or product.updated event to RabbitMQ.
func (g *Gateway) publishProductEvent(ctx context.Context, p *entity.Product, isUpdate bool) {
	eventType := rabbitmq.EventProductCreated
	routingKey := rabbitmq.RoutingKeyProductCreated
	if isUpdate {
		eventType = rabbitmq.EventProductUpdated
		routingKey = rabbitmq.RoutingKeyProductUpdated
	}

	event := rabbitmq.ProductEvent{
		EventType:  eventType,
		OccurredAt: time.Now(),
		ProductID:  p.Id,
		Product: &rabbitmq.ProductPayload{
			ID:              p.Id,
			SKU:             p.SKU,
			Name:            p.Name,
			TypeProductID:   p.TypeProductID,
			TypeProductName: p.TypeProductName,
			Description:     p.Description,
			Unit:            p.Unit,
			Stock:           p.Stock,
			Price:           p.Price,
		},
	}

	if err := g.publisher.Publish(ctx, routingKey, event); err != nil {
		logger.Error(ctx, "publish product event failed", err, "event_type", string(eventType), "product_id", p.Id)
	}
}

// publishDeleteEvent publishes a product.deleted event to RabbitMQ.
func (g *Gateway) publishDeleteEvent(ctx context.Context, id int64) {
	event := rabbitmq.ProductEvent{
		EventType:  rabbitmq.EventProductDeleted,
		OccurredAt: time.Now(),
		ProductID:  id,
	}

	if err := g.publisher.Publish(ctx, rabbitmq.RoutingKeyProductDeleted, event); err != nil {
		logger.Error(ctx, "publish delete event failed", err, "product_id", id)
	}
}
