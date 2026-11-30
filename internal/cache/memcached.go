package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bradfitz/gomemcache/memcache"

	"github.com/mofach/gin-gonic/internal/config"
)

type memcachedCache struct {
	client *memcache.Client
	prefix string
}

func init() {
	register("memcached", func(cfg config.Cache) (Cache, error) {
		client := memcache.New(splitAddrs(cfg.Addr, "127.0.0.1:11211")...)
		if err := client.Ping(); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("cache memcached ping: %w", err)
		}
		return &memcachedCache{
			client: client,
			prefix: cfg.Prefix,
		}, nil
	})
}

func (m *memcachedCache) key(k string) string { return m.prefix + k }

func (m *memcachedCache) Get(_ context.Context, key string) ([]byte, error) {
	item, err := m.client.Get(m.key(key))
	if errors.Is(err, memcache.ErrCacheMiss) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return item.Value, nil
}

func (m *memcachedCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	var exp int32
	if ttl > 0 {
		exp = int32(ttl.Seconds())
		if exp < 1 {
			exp = 1
		}
	}
	return m.client.Set(&memcache.Item{
		Key:        m.key(key),
		Value:      value,
		Expiration: exp,
	})
}

func (m *memcachedCache) Delete(_ context.Context, key string) error {
	err := m.client.Delete(m.key(key))
	if errors.Is(err, memcache.ErrCacheMiss) {
		return nil
	}
	return err
}

func (m *memcachedCache) Exists(ctx context.Context, key string) (bool, error) {
	_, err := m.Get(ctx, key)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return false, err
}

// Flush clears all items on the Memcached server (Memcached does not support prefix-scoped flush).
func (m *memcachedCache) Flush(_ context.Context) error {
	return m.client.FlushAll()
}

func (m *memcachedCache) Close() error {
	return m.client.Close()
}
