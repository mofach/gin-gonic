package config

// Database mirrors Laravel's style: pick a connection with DB_CONNECTION
// (sqlite | mysql | postgres | sqlserver) and fill in the matching DB_* values.
type Database struct {
	Connection  string `envconfig:"DB_CONNECTION" default:"sqlite" validate:"oneof=sqlite mysql postgres sqlserver"`
	Host        string `envconfig:"DB_HOST" default:"127.0.0.1"`
	Port        string `envconfig:"DB_PORT"`                                                   // empty = driver default
	Name        string `envconfig:"DB_DATABASE" default:"database.sqlite" validate:"required"` // sqlite: file path
	Username    string `envconfig:"DB_USERNAME"`
	Password    string `envconfig:"DB_PASSWORD"`
	SSLMode     string `envconfig:"DB_SSLMODE" default:"disable"` // postgres
	Charset     string `envconfig:"DB_CHARSET" default:"utf8mb4"` // mysql
	Timezone    string `envconfig:"DB_TIMEZONE" default:"UTC"`
	AutoMigrate bool   `envconfig:"DB_AUTO_MIGRATE" default:"true"`
	Debug       bool   `envconfig:"DB_DEBUG" default:"false"`
}
