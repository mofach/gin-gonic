package config

import "time"

// Cache holds configuration for caching.
// Driver options:
//   - In-memory: "otter" (default) | "ristretto"
//   - External:  "redis" | "valkey" | "memcached"
type Cache struct {
	Driver     string        `envconfig:"CACHE_DRIVER" default:"otter" validate:"oneof=otter ristretto redis valkey memcached"`
	Prefix     string        `envconfig:"CACHE_PREFIX" default:"app:"`
	DefaultTTL time.Duration `envconfig:"CACHE_DEFAULT_TTL" default:"5m" validate:"gt=0"`

	// In-memory capacity settings (used by otter & ristretto)
	MemoryMaxItems int   `envconfig:"CACHE_MEMORY_MAX_ITEMS" default:"10000" validate:"gt=0"`
	MemoryMaxBytes int64 `envconfig:"CACHE_MEMORY_MAX_BYTES" default:"67108864" validate:"gt=0"` // 64 MiB (ristretto)

	// External cache connection (redis | valkey | memcached)
	// Comma-separated addresses supported for valkey/memcached.
	// Empty defaults to driver standard: 127.0.0.1:6379 (redis/valkey) or 127.0.0.1:11211 (memcached).
	Addr     string `envconfig:"CACHE_ADDR"`
	Password string `envconfig:"CACHE_PASSWORD"`
	DB       int    `envconfig:"CACHE_DB" default:"0" validate:"gte=0"`
}
