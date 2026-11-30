package database

import (
	"fmt"
	"net/url"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/mofach/gin-gonic/internal/config"
)

func init() {
	register("mysql", func(c config.Database) gorm.Dialector {
		port := orDefault(c.Port, "3306")
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=%s",
			c.Username, c.Password, c.Host, port, c.Name, c.Charset, url.QueryEscape(c.Timezone))
		return mysql.Open(dsn)
	})
}
