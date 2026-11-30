package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/valkey-io/valkey-go"

	"github.com/mofach/gin-gonic/internal/config"
)

type valkeyCache struct {
	client valkey.Client
	prefix string
}

func init() {
	register("valkey", func(cfg config.Cache) (Cache, error) {
		client, err := valkey.NewClient(valkey.ClientOption{
			InitAddress: splitAddrs(cfg.Addr, "127.0.0.1:6379"),
			Password:    cfg.Password,
			SelectDB:    cfg.DB,
		})
		if err != nil {
			return nil, fmt.Errorf("cache valkey: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Do(ctx, client.B().Ping().Build()).Error(); err != nil {
			client.Close()
			return nil, fmt.Errorf("cache valkey ping: %w", err)
		}

		return &valkeyCache{
			client: client,
			prefix: cfg.Prefix,
		}, nil
	})
}

func (v *valkeyCache) key(k string) string { return v.prefix + k }

func (v *valkeyCache) Get(ctx context.Context, key string) ([]byte, error) {
	b, err := v.client.Do(ctx, v.client.B().Get().Key(v.key(key)).Build()).AsBytes()
	if valkey.IsValkeyNil(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (v *valkeyCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if ttl > 0 {
		return v.client.Do(ctx, v.client.B().Set().Key(v.key(key)).Value(valkey.BinaryString(value)).Px(ttl).Build()).Error()
	}
	return v.client.Do(ctx, v.client.B().Set().Key(v.key(key)).Value(valkey.BinaryString(value)).Build()).Error()
}

func (v *valkeyCache) Delete(ctx context.Context, key string) error {
	return v.client.Do(ctx, v.client.B().Del().Key(v.key(key)).Build()).Error()
}

func (v *valkeyCache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := v.client.Do(ctx, v.client.B().Exists().Key(v.key(key)).Build()).AsInt64()
	return n > 0, err
}

func (v *valkeyCache) Flush(ctx context.Context) error {
	if v.prefix == "" {
		return v.client.Do(ctx, v.client.B().Flushdb().Build()).Error()
	}

	var cursor uint64
	pattern := v.prefix + "*"
	for {
		res, err := v.client.Do(ctx, v.client.B().Scan().Cursor(cursor).Match(pattern).Count(100).Build()).AsScanEntry()
		if err != nil {
			return err
		}
		if len(res.Elements) > 0 {
			if err := v.client.Do(ctx, v.client.B().Del().Key(res.Elements...).Build()).Error(); err != nil {
				return err
			}
		}
		cursor = res.Cursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

func (v *valkeyCache) Close() error {
	v.client.Close()
	return nil
}
