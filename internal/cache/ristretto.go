package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/dgraph-io/ristretto/v2"

	"github.com/mofach/gin-gonic/internal/config"
)

type ristrettoCache struct {
	client *ristretto.Cache[string, []byte]
	prefix string
}

func init() {
	register("ristretto", func(cfg config.Cache) (Cache, error) {
		c, err := ristretto.NewCache(&ristretto.Config[string, []byte]{
			NumCounters: int64(cfg.MemoryMaxItems) * 10,
			MaxCost:     cfg.MemoryMaxBytes,
			BufferItems: 64,
		})
		if err != nil {
			return nil, fmt.Errorf("cache ristretto: %w", err)
		}
		return &ristrettoCache{
			client: c,
			prefix: cfg.Prefix,
		}, nil
	})
}

func (r *ristrettoCache) key(k string) string { return r.prefix + k }

func (r *ristrettoCache) Get(_ context.Context, key string) ([]byte, error) {
	val, ok := r.client.Get(r.key(key))
	if !ok {
		return nil, ErrNotFound
	}
	return cloneBytes(val), nil
}

func (r *ristrettoCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	cp := cloneBytes(value)
	cost := int64(len(cp))
	if cost <= 0 {
		cost = 1
	}
	if ttl < 0 {
		ttl = 0
	}
	r.client.SetWithTTL(r.key(key), cp, cost, ttl)
	return nil
}

func (r *ristrettoCache) Delete(_ context.Context, key string) error {
	r.client.Del(r.key(key))
	return nil
}

func (r *ristrettoCache) Exists(_ context.Context, key string) (bool, error) {
	_, ok := r.client.Get(r.key(key))
	return ok, nil
}

func (r *ristrettoCache) Flush(_ context.Context) error {
	r.client.Clear()
	return nil
}

func (r *ristrettoCache) Close() error {
	r.client.Close()
	return nil
}
