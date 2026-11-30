package storage

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/mofach/gin-gonic/internal/config"
)

// Storage is the unified interface for file and object storage operations.
type Storage interface {
	// Put uploads file content to the specified path/key.
	Put(ctx context.Context, path string, content io.Reader, size int64, contentType string) error
	// Get retrieves a file stream for reading. Caller is responsible for closing the returned reader.
	Get(ctx context.Context, path string) (io.ReadCloser, error)
	// Delete removes a file at the specified path/key.
	Delete(ctx context.Context, path string) error
	// Exists checks whether a file exists at the specified path/key.
	Exists(ctx context.Context, path string) (bool, error)
	// URL returns the public (permanent) URL for accessing the file.
	URL(path string) string
	// PresignedURL returns a time-limited pre-signed URL for temporary access.
	// For the local driver this returns the same value as URL().
	PresignedURL(ctx context.Context, path string, ttl time.Duration) (string, error)
}

// Driver initializes a storage implementation based on configuration.
type Driver func(cfg config.Storage) (Storage, error)

var drivers = map[string]Driver{}

// register is called from each driver's init() function.
// To remove a driver, simply delete its file and run `go mod tidy`.
func register(name string, d Driver) {
	drivers[name] = d
}

// New initializes the storage driver specified in cfg.Driver (STORAGE_DISK).
func New(cfg config.Storage) (Storage, error) {
	driver, ok := drivers[cfg.Driver]
	if !ok {
		names := make([]string, 0, len(drivers))
		for n := range drivers {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("unsupported STORAGE_DISK %q (available: %s)", cfg.Driver, strings.Join(names, ", "))
	}
	return driver(cfg)
}
