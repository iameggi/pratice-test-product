package gateway

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"pratice-test/config"
	"pratice-test/pkg/rediscache"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"pratice-test/rabbitmq"
)

type CacheTTL struct {
	ProductDetail     time.Duration
	ProductList       time.Duration
	TypeProductDetail time.Duration
	TypeProductList   time.Duration
}

type ESConfig struct {
	URL           string
	Index         string
	MinTermFreq   int
	MinDocFreq    int
	MaxQueryTerms int
}

type Gateway struct {
	client    *http.Client
	db        *sql.DB
	cache     *rediscache.Cache
	ttl       CacheTTL
	es        *elasticsearch.Client
	esCfg     ESConfig
	publisher *rabbitmq.Publisher // nil when RabbitMQ is not configured
}

func NewGateway(dsn, redisAddr, redisPassword string, esCfg ESConfig, pub *rabbitmq.Publisher, cfg config.Config) *Gateway {
	log.Println(">> Called, call database")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Fail connect to database: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Fail ping database: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Fail connect to Redis: %v", err)
	}

	gw := &Gateway{
		client:    &http.Client{Timeout: 30 * time.Second},
		db:        db,
		cache:     rediscache.New(rdb),
		esCfg:     esCfg,
		publisher: pub,
		ttl: CacheTTL{
			ProductDetail:     cfg.GetProductDetailCacheTTL(),
			ProductList:       cfg.GetProductListCacheTTL(),
			TypeProductDetail: cfg.GetTypeDetailCacheTTL(),
			TypeProductList:   cfg.GetTypeListCacheTTL(),
		},
	}

	esClient, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{esCfg.URL},
	})
	if err != nil {
		log.Printf("[WARN] Elasticsearch client init failed: %v — recommendation feature disabled", err)
		return gw
	}

	res, err := esClient.Ping()
	if err != nil || res.IsError() {
		log.Printf("[WARN] Elasticsearch unreachable at %s — recommendation feature disabled", esCfg.URL)
		return gw
	}
	res.Body.Close()

	gw.es = esClient
	gw.ensureProductIndex()
	log.Println(">> Elasticsearch connected and product index ready")

	return gw
}
