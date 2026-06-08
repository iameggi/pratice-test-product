package config

import (
	"log"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config interface {
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool

	GetDatabaseDSN() string

	GetJWTExpiration() time.Duration
	GetJWTSecret() string

	GetServerPort() string

	GetRedisAddr() string
	GetRedisPassword() string

	GetElasticsearchURL() string
	GetElasticsearchIndex() string
	GetESMinTermFreq() int
	GetESMinDocFreq() int
	GetESMaxQueryTerms() int

	GetRabbitMQURL() string
	GetRabbitMQExchange() string
	GetRabbitMQExchangeDLX() string
	GetRabbitMQQueueElastic() string
	GetRabbitMQQueueDLQ() string
	GetRabbitMQPrefetchCount() int
	GetRabbitMQReconnectDelay() time.Duration
	GetRabbitMQPublishConfirmTimeout() time.Duration
	GetRabbitMQMaxRetries() int

	GetProductDetailCacheTTL() time.Duration
	GetProductListCacheTTL() time.Duration
	GetTypeDetailCacheTTL() time.Duration
	GetTypeListCacheTTL() time.Duration
}

type viperConfig struct{}

func NewViperConfig() Config {
	v := &viperConfig{}
	v.Init()
	return v
}

func (v *viperConfig) Init() {
	viper.SetConfigFile("config.toml")
	viper.SetConfigType("toml")

	viper.AddConfigPath(".")
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Fatalf("Fatal error config file: %s \n", err)
		}
	}
	viper.SetEnvPrefix("MYAPP")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	log.Println("TOML configuration loaded successfully.")
}

func (v *viperConfig) GetDatabaseDSN() string {
	dbUser := v.GetString("database.username")
	dbPass := v.GetString("database.password")
	dbHost := v.GetString("database.host")
	dbPort := v.GetString("database.port")
	dbName := v.GetString("database.name")

	if dbHost == "" {
		dbHost = "127.0.0.1"
		dbPort = "3306"
	}

	return dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&clientFoundRows=true"
}

func (v *viperConfig) GetRedisAddr() string {
	host := v.GetString("redis.host")
	port := v.GetString("redis.port")
	return host + ":" + port
}

func (v *viperConfig) GetRedisPassword() string {
	return v.GetString("redis.password")
}

func (v *viperConfig) GetElasticsearchURL() string {
	url := v.GetString("elasticsearch.url")
	if url == "" {
		return "http://127.0.0.1:9200"
	}
	return url
}

func (v *viperConfig) GetElasticsearchIndex() string {
	idx := v.GetString("elasticsearch.index")
	if idx == "" {
		return "products"
	}
	return idx
}

func (v *viperConfig) GetESMinTermFreq() int {
	if n := v.GetInt("elasticsearch.min_term_freq"); n > 0 {
		return n
	}
	return 1
}

func (v *viperConfig) GetESMinDocFreq() int {
	if n := v.GetInt("elasticsearch.min_doc_freq"); n > 0 {
		return n
	}
	return 1
}

func (v *viperConfig) GetESMaxQueryTerms() int {
	if n := v.GetInt("elasticsearch.max_query_terms"); n > 0 {
		return n
	}
	return 12
}

func (v *viperConfig) GetRabbitMQURL() string {
	return v.GetString("rabbitmq.url")
}

func (v *viperConfig) GetRabbitMQExchange() string {
	if s := v.GetString("rabbitmq.exchange"); s != "" {
		return s
	}
	return "product_events"
}

func (v *viperConfig) GetRabbitMQExchangeDLX() string {
	if s := v.GetString("rabbitmq.exchange_dlx"); s != "" {
		return s
	}
	return "product_events.dlx"
}

func (v *viperConfig) GetRabbitMQQueueElastic() string {
	if s := v.GetString("rabbitmq.queue_elastic"); s != "" {
		return s
	}
	return "product.sync.elasticsearch"
}

func (v *viperConfig) GetRabbitMQQueueDLQ() string {
	if s := v.GetString("rabbitmq.queue_dlq"); s != "" {
		return s
	}
	return "product.sync.elasticsearch.dlq"
}

func (v *viperConfig) GetRabbitMQPrefetchCount() int {
	if n := v.GetInt("rabbitmq.prefetch_count"); n > 0 {
		return n
	}
	return 10
}

func (v *viperConfig) GetRabbitMQReconnectDelay() time.Duration {
	raw := v.GetString("rabbitmq.reconnect_delay")
	if d, err := time.ParseDuration(raw); err == nil {
		return d
	}
	return 3 * time.Second
}

func (v *viperConfig) GetRabbitMQPublishConfirmTimeout() time.Duration {
	raw := v.GetString("rabbitmq.publish_confirm_timeout")
	if d, err := time.ParseDuration(raw); err == nil {
		return d
	}
	return 5 * time.Second
}

func (v *viperConfig) GetRabbitMQMaxRetries() int {
	if n := v.GetInt("rabbitmq.max_retries"); n > 0 {
		return n
	}
	return 3
}

func (v *viperConfig) GetJWTSecret() string {
	secret := v.GetString("jwt.secret")
	if secret == "" {
		log.Fatal("Missing jwt secret, open config.toml pls")
	}
	return secret
}

func (v *viperConfig) GetJWTExpiration() time.Duration {
	raw := v.GetString("jwt.expiration")
	if raw == "" {
		log.Fatal("missing jwt expiredtation, see toml config b")
	}

	duration, err := time.ParseDuration(raw)
	if err != nil {
		log.Fatalf("jwt.expiration invalid: %q, example: 24h, 30m, 1h30m", raw)
	}

	return duration
}

func (v *viperConfig) GetServerPort() string {
	port := v.GetString("server.port")
	if port == "" {
		return "3000"
	}
	return port
}

func (v *viperConfig) GetString(key string) string {
	return strings.TrimSpace(viper.GetString(key))
}

func (v *viperConfig) GetInt(key string) int {
	return viper.GetInt(key)
}

func (v *viperConfig) GetBool(key string) bool {
	return viper.GetBool(key)
}
