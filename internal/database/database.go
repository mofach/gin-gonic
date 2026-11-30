package database

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/mofach/gin-gonic/internal/config"
)

// Driver builds a GORM dialector from config.
type Driver func(cfg config.Database) gorm.Dialector

var drivers = map[string]Driver{}

// register is called from each driver file's init().
// To drop a driver you don't need, just delete its file (then `go mod tidy`).
func register(name string, d Driver) { drivers[name] = d }

// Connect opens the connection selected by cfg.Connection (DB_CONNECTION).
func Connect(cfg config.Database) (*gorm.DB, error) {
	d, ok := drivers[cfg.Connection]
	if !ok {
		names := make([]string, 0, len(drivers))
		for n := range drivers {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("unsupported DB_CONNECTION %q (available: %s)", cfg.Connection, strings.Join(names, ", "))
	}

	level := logger.Warn
	if cfg.Debug {
		level = logger.Info
	}
	db, err := gorm.Open(d(cfg), &gorm.Config{Logger: logger.Default.LogMode(level)})
	if err != nil {
		return nil, err
	}

	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxLifetime(time.Hour)
	}
	return db, nil
}

// Models collects entity structs across all modules for auto-migration.
// Register your module models here.
func Models() []any {
	var m []any
	// Example:
	// m = append(m, &item.Item{})
	return m
}

// Migrate runs AutoMigrate for all models registered in Models().
func Migrate(db *gorm.DB) error {
	models := Models()
	if len(models) == 0 {
		return nil
	}
	return db.AutoMigrate(models...)
}
