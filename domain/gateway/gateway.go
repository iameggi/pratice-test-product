package gateway

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"pratice-test/config"
	"pratice-test/pkg/rediscache"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

type CacheTTL struct {
	ProductDetail     time.Duration
	ProductList       time.Duration
	TypeProductDetail time.Duration
	TypeProductList   time.Duration
}

type Gateway struct {
	client *http.Client
	db     *sql.DB
	cache  *rediscache.Cache
	ttl    CacheTTL
}

func NewGateway(dsn, redisAddr, redisPassword string, cfg config.Config) *Gateway {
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

	return &Gateway{
		client: &http.Client{Timeout: 30 * time.Second},
		db:     db,
		cache:  rediscache.New(rdb),
		ttl: CacheTTL{
			ProductDetail:     cfg.GetProductDetailCacheTTL(),
			ProductList:       cfg.GetProductListCacheTTL(),
			TypeProductDetail: cfg.GetTypeDetailCacheTTL(),
			TypeProductList:   cfg.GetTypeListCacheTTL(),
		},
	}
}
