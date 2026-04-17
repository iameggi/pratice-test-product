package config

import (
	"log"
	"time"
)

func (v *viperConfig) GetProductDetailCacheTTL() time.Duration {
	return v.parseDuration("redis_cache_time.product_detail", "5m")
}

func (v *viperConfig) GetProductListCacheTTL() time.Duration {
	return v.parseDuration("redis_cache_time.product_list", "2m")
}

func (v *viperConfig) GetTypeDetailCacheTTL() time.Duration {
	return v.parseDuration("redis_cache_time.type_detail", "1h")
}

func (v *viperConfig) GetTypeListCacheTTL() time.Duration {
	return v.parseDuration("redis_cache_time.type_list", "30m")
}

func (v *viperConfig) parseDuration(key, fallback string) time.Duration {
	raw := v.GetString(key)
	if raw == "" {
		raw = fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		log.Fatalf("%s format tidak valid: %q, contoh: 5m, 1h", key, raw)
	}
	return d
}
