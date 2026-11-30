package database

import (
	"github.com/glebarez/sqlite" // pure Go, no CGO required
	"gorm.io/gorm"

	"github.com/mofach/gin-gonic/internal/config"
)

func init() {
	register("sqlite", func(c config.Database) gorm.Dialector {
		return sqlite.Open(c.Name) // DB_DATABASE = file path (or ":memory:")
	})
}
