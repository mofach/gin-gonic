package config

// Mail holds configuration for sending emails.
// Driver options: "smtp" (real SMTP server) | "log" (prints to console for local dev/testing)
type Mail struct {
	Driver      string `envconfig:"MAIL_MAILER" default:"log" validate:"oneof=smtp log"`
	Host        string `envconfig:"MAIL_HOST" default:"127.0.0.1"`
	Port        int    `envconfig:"MAIL_PORT" default:"1025"`
	Username    string `envconfig:"MAIL_USERNAME"`
	Password    string `envconfig:"MAIL_PASSWORD"`
	Encryption  string `envconfig:"MAIL_ENCRYPTION" default:"none" validate:"oneof=none tls ssl starttls"`
	FromAddress string `envconfig:"MAIL_FROM_ADDRESS" default:"noreply@example.com" validate:"required,email"`
	FromName    string `envconfig:"MAIL_FROM_NAME" default:"App"`
}
