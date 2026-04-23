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
	dbTimezone := v.GetString("database.timezone")

	if dbHost == "" {
		dbHost = "127.0.0.1"
		dbPort = "3306"
	}

	return dbUser + ":" + dbPass + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName + "?parseTime=true&clientFoundRows=true&loc=" + dbTimezone
}

func (v *viperConfig) GetRedisAddr() string {
	host := v.GetString("redis.host")
	port := v.GetString("redis.port")
	return host + ":" + port
}

func (v *viperConfig) GetRedisPassword() string {
	return v.GetString("redis.password")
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
