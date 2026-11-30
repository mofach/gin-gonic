package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/maypok86/otter/v2"

	"github.com/mofach/gin-gonic/internal/config"
)

type otterCache struct {
	client *otter.Cache[string, []byte]
	prefix string
}

func init() {
	register("otter", func(cfg config.Cache) (Cache, error) {
		c, err := otter.New[string, []byte](&otter.Options[string, []byte]{
			MaximumSize: cfg.MemoryMaxItems,
		})
		if err != nil {
			return nil, fmt.Errorf("cache otter: %w", err)
		}
		return &otterCache{
			client: c,
			prefix: cfg.Prefix,
		}, nil
	})
}

func (o *otterCache) key(k string) string { return o.prefix + k }

func (o *otterCache) Get(_ context.Context, key string) ([]byte, error) {
	val, ok := o.client.GetIfPresent(o.key(key))
	if !ok {
		return nil, ErrNotFound
	}
	return cloneBytes(val), nil
}

func (o *otterCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	fullKey := o.key(key)
	o.client.Set(fullKey, cloneBytes(value))
	if ttl > 0 {
		o.client.SetExpiresAfter(fullKey, ttl)
	}
	return nil
}

func (o *otterCache) Delete(_ context.Context, key string) error {
	o.client.Invalidate(o.key(key))
	return nil
}

func (o *otterCache) Exists(_ context.Context, key string) (bool, error) {
	_, ok := o.client.GetIfPresent(o.key(key))
	return ok, nil
}

func (o *otterCache) Flush(_ context.Context) error {
	o.client.InvalidateAll()
	return nil
}

func (o *otterCache) Close() error {
	o.client.StopAllGoroutines()
	return nil
}
