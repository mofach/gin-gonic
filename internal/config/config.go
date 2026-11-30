package config

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Config is the root configuration loaded from environment variables (and optional .env).
// Embedded structs keep env variable keys flat (APP_ENV, PORT, DB_CONNECTION, STORAGE_DISK, MAIL_MAILER, CACHE_DRIVER).
type Config struct {
	App
	Server
	Database
	Storage
	Mail
	Cache
}

// Load reads .env (if present), parses env vars into Config, and validates it.
func Load() (*Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if err := validator.New().Struct(c); err != nil {
		return err
	}
	if c.Database.Connection != "sqlite" && c.Database.Username == "" {
		return errors.New("DB_USERNAME is required for " + c.Database.Connection)
	}
	if c.Storage.Driver == "s3" {
		if c.Storage.S3Bucket == "" {
			return errors.New("STORAGE_S3_BUCKET is required when STORAGE_DISK=s3")
		}
		if c.Storage.S3AccessKey == "" || c.Storage.S3SecretKey == "" {
			return errors.New("STORAGE_S3_ACCESS_KEY and STORAGE_S3_SECRET_KEY are required when STORAGE_DISK=s3")
		}
	}
	if c.Mail.Driver == "smtp" && c.Mail.Host == "" {
		return errors.New("MAIL_HOST is required when MAIL_MAILER=smtp")
	}
	return nil
}
