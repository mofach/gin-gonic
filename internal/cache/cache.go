package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/mofach/gin-gonic/internal/config"
)

// ErrNotFound is returned when a cache key does not exist or has expired.
var ErrNotFound = errors.New("cache: key not found")

// Cache is the unified interface for in-memory and external cache backends.
type Cache interface {
	// Get retrieves a raw value by key. Returns ErrNotFound if missing or expired.
	Get(ctx context.Context, key string) ([]byte, error)
	// Set stores a value with an optional TTL (ttl <= 0 means no expiration).
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	// Delete removes a key from the cache.
	Delete(ctx context.Context, key string) error
	// Exists checks whether a key exists and has not expired.
	Exists(ctx context.Context, key string) (bool, error)
	// Flush removes all keys managed by this cache instance.
	Flush(ctx context.Context) error
	// Close releases underlying resources (connections or background goroutines).
	Close() error
}

// Driver initializes a cache implementation based on configuration.
type Driver func(cfg config.Cache) (Cache, error)

var drivers = map[string]Driver{}

// register is called from each driver's init() function.
// To remove a driver, delete its file and run `go mod tidy`.
func register(name string, d Driver) {
	drivers[name] = d
}

// New initializes the cache driver specified in cfg.Driver (CACHE_DRIVER).
func New(cfg config.Cache) (Cache, error) {
	driver, ok := drivers[cfg.Driver]
	if !ok {
		names := make([]string, 0, len(drivers))
		for n := range drivers {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("unsupported CACHE_DRIVER %q (available: %s)", cfg.Driver, strings.Join(names, ", "))
	}
	return driver(cfg)
}

// SetJSON marshals v to JSON and stores it under key with the given TTL.
func SetJSON(ctx context.Context, c Cache, key string, v any, ttl time.Duration) error {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("cache marshal: %w", err)
	}
	return c.Set(ctx, key, b, ttl)
}

// GetJSON retrieves a JSON-encoded value by key and unmarshals it into T.
func GetJSON[T any](ctx context.Context, c Cache, key string) (T, error) {
	var zero T
	b, err := c.Get(ctx, key)
	if err != nil {
		return zero, err
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		return zero, fmt.Errorf("cache unmarshal: %w", err)
	}
	return out, nil
}
