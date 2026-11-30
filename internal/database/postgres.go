package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/mofach/gin-gonic/internal/config"
)

func init() {
	register("postgres", func(c config.Database) gorm.Dialector {
		dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
			c.Host, orDefault(c.Port, "5432"), c.Username, c.Password, c.Name, c.SSLMode, c.Timezone)
		return postgres.Open(dsn)
	})
}
