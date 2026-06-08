package app

import (
	"log"
	"pratice-test/config"
	"pratice-test/domain/gateway"
	mqhandler "pratice-test/rabbitmq/handler"
	"time"

	"pratice-test/rabbitmq"
	"pratice-test/usecase/authlogin"
	"pratice-test/usecase/authregistration"
	"pratice-test/usecase/productdatacreate"
	"pratice-test/usecase/productdatadelete"
	"pratice-test/usecase/productdataread"
	"pratice-test/usecase/productdatareadone"
	"pratice-test/usecase/productdataupdate"
	"pratice-test/usecase/productrecommendation"
	"pratice-test/usecase/typeproductdatacreate"
	"pratice-test/usecase/typeproductdatadelete"
	"pratice-test/usecase/typeproductdataread"
	"pratice-test/usecase/typeproductdatareadone"
	"pratice-test/usecase/typeproductdataupdate"

	"github.com/google/wire"
)

// ProvidePublisher creates the RabbitMQ publisher connection (used by the gateway
// to publish product write events). Returns nil if RabbitMQ is not configured —
// the gateway handles a nil publisher gracefully.
func ProvidePublisher(cfg config.Config) *rabbitmq.Publisher {
	url := cfg.GetRabbitMQURL()
	if url == "" {
		log.Println("[RabbitMQ] URL not configured — publisher disabled")
		return nil
	}

	cm := rabbitmq.NewConnectionManager(rabbitmq.ConnectionConfig{
		URL:            url,
		ReconnectDelay: cfg.GetRabbitMQReconnectDelay(),
	})

	if err := cm.Connect(); err != nil {
		log.Printf("[RabbitMQ] Publisher connection failed: %v — publishing disabled", err)
		return nil
	}

	log.Println("[RabbitMQ] Publisher connection established")
	return rabbitmq.NewPublisher(rabbitmq.PublisherConfig{
		ConnectionManager:     cm,
		Exchange:              cfg.GetRabbitMQExchange(),
		PublishConfirmTimeout: cfg.GetRabbitMQPublishConfirmTimeout(),
	})
}

// ProvideConsumer creates the RabbitMQ consumer that indexes product events
// into Elasticsearch. Returns nil if RabbitMQ is not configured.
// The consumer uses a dedicated connection (separate from the publisher) as
// recommended by RabbitMQ to prevent head-of-line blocking.
func ProvideConsumer(cfg config.Config, indexer mqhandler.ESProductIndexer) *rabbitmq.Consumer {
	url := cfg.GetRabbitMQURL()
	if url == "" {
		return nil
	}

	cm := rabbitmq.NewConnectionManager(rabbitmq.ConnectionConfig{
		URL:            url,
		ReconnectDelay: cfg.GetRabbitMQReconnectDelay(),
	})

	if err := cm.Connect(); err != nil {
		log.Printf("[RabbitMQ] Consumer connection failed: %v — consumer disabled", err)
		return nil
	}

	topoCfg := rabbitmq.TopologyConfig{
		Exchange:    cfg.GetRabbitMQExchange(),
		ExchangeDLX: cfg.GetRabbitMQExchangeDLX(),
		Queue:       cfg.GetRabbitMQQueueElastic(),
		QueueDLQ:    cfg.GetRabbitMQQueueDLQ(),
	}
	if err := rabbitmq.SetupTopology(cm, topoCfg); err != nil {
		log.Printf("[RabbitMQ] Topology setup failed: %v — consumer disabled", err)
		return nil
	}

	h := mqhandler.NewElasticIndexerHandler(indexer)

	return rabbitmq.NewConsumer(rabbitmq.ConsumerConfig{
		ConnectionManager: cm,
		Queue:             cfg.GetRabbitMQQueueElastic(),
		PrefetchCount:     cfg.GetRabbitMQPrefetchCount(),
		MaxRetries:        cfg.GetRabbitMQMaxRetries(),
		Handler:           h.Handle,
	})
}

func ProvideGateway(cfg config.Config, pub *rabbitmq.Publisher) *gateway.Gateway {
	esCfg := gateway.ESConfig{
		URL:           cfg.GetElasticsearchURL(),
		Index:         cfg.GetElasticsearchIndex(),
		MinTermFreq:   cfg.GetESMinTermFreq(),
		MinDocFreq:    cfg.GetESMinDocFreq(),
		MaxQueryTerms: cfg.GetESMaxQueryTerms(),
	}
	return gateway.NewGateway(
		cfg.GetDatabaseDSN(),
		cfg.GetRedisAddr(),
		cfg.GetRedisPassword(),
		esCfg,
		pub,
		cfg,
	)
}

type JWTSecret string
type JWTExpiration time.Duration

func ProvideJWTSecret(cfg config.Config) JWTSecret {
	return JWTSecret(cfg.GetJWTSecret())
}

func ProvideJWTExpiration(cfg config.Config) JWTExpiration {
	return JWTExpiration(cfg.GetJWTExpiration())
}

func ProvideAuthLoginUsecase(
	outport authlogin.Outport,
	secret JWTSecret,
	expiration JWTExpiration,
) authlogin.Inport {
	return authlogin.NewUsecase(
		outport,
		string(secret),
		time.Duration(expiration),
	)
}

var UsecaseSet = wire.NewSet(
	ProvideAuthLoginUsecase,
	authregistration.NewUsecase,

	productdatacreate.NewUsecase,
	productdatareadone.NewUsecase,
	productdataread.NewUsecase,
	productdataupdate.NewUsecase,
	productdatadelete.NewUsecase,
	productrecommendation.NewUsecase,

	typeproductdatacreate.NewUsecase,
	typeproductdataread.NewUsecase,
	typeproductdatareadone.NewUsecase,
	typeproductdataupdate.NewUsecase,
	typeproductdatadelete.NewUsecase,
)

var GatewayBindingSet = wire.NewSet(
	ProvidePublisher,
	ProvideGateway,

	wire.Bind(new(authlogin.Outport), new(*gateway.Gateway)),
	wire.Bind(new(authregistration.Outport), new(*gateway.Gateway)),

	wire.Bind(new(productdatacreate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdatareadone.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdataread.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdataupdate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdatadelete.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productrecommendation.Outport), new(*gateway.Gateway)),

	wire.Bind(new(typeproductdatacreate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdataread.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdatareadone.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdataupdate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdatadelete.Outport), new(*gateway.Gateway)),
)

var MQConsumerSet = wire.NewSet(
	ProvideConsumer,
	wire.Bind(new(mqhandler.ESProductIndexer), new(*gateway.Gateway)),
)
