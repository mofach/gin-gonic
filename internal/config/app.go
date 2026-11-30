package config

type App struct {
	Env string `envconfig:"APP_ENV" default:"development" validate:"oneof=development staging production"`
}
