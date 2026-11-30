package database

import (
	"fmt"
	"net/url"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"

	"github.com/mofach/gin-gonic/internal/config"
)

func init() {
	register("sqlserver", func(c config.Database) gorm.Dialector {
		u := url.URL{
			Scheme:   "sqlserver",
			User:     url.UserPassword(c.Username, c.Password),
			Host:     fmt.Sprintf("%s:%s", c.Host, orDefault(c.Port, "1433")),
			RawQuery: url.Values{"database": {c.Name}}.Encode(),
		}
		return sqlserver.Open(u.String())
	})
}
