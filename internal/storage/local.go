package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mofach/gin-gonic/internal/config"
)

type localStorage struct {
	root    string
	baseURL string
}

func init() {
	register("local", func(cfg config.Storage) (Storage, error) {
		root := filepath.Clean(cfg.LocalRoot)
		if err := os.MkdirAll(root, 0755); err != nil {
			return nil, err
		}
		return &localStorage{
			root:    root,
			baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		}, nil
	})
}

func (l *localStorage) fullPath(path string) string {
	cleanPath := filepath.Clean(filepath.FromSlash(path))
	return filepath.Join(l.root, cleanPath)
}

func (l *localStorage) Put(_ context.Context, path string, content io.Reader, _ int64, _ string) error {
	dest := l.fullPath(path)
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}

	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, content)
	return err
}

func (l *localStorage) Get(_ context.Context, path string) (io.ReadCloser, error) {
	return os.Open(l.fullPath(path))
}

func (l *localStorage) Delete(_ context.Context, path string) error {
	err := os.Remove(l.fullPath(path))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (l *localStorage) Exists(_ context.Context, path string) (bool, error) {
	_, err := os.Stat(l.fullPath(path))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func (l *localStorage) URL(path string) string {
	clean := strings.TrimLeft(filepath.ToSlash(path), "/")
	if l.baseURL == "" {
		return clean
	}
	return l.baseURL + "/" + clean
}

// PresignedURL returns the same value as URL() for the local driver.
func (l *localStorage) PresignedURL(_ context.Context, path string, _ time.Duration) (string, error) {
	return l.URL(path), nil
}
