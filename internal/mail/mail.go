package mail

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/mofach/gin-gonic/internal/config"
)

// Attachment represents an email attachment.
type Attachment struct {
	Filename string
	Content  []byte
}

// Message holds the content and recipient list for an email.
type Message struct {
	To          []string
	Cc          []string
	Bcc         []string
	Subject     string
	Body        string // HTML or Plain Text
	IsHTML      bool
	Attachments []Attachment
}

// Mailer is the unified interface for sending emails.
type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

// Driver initializes a mailer implementation based on configuration.
type Driver func(cfg config.Mail) (Mailer, error)

var drivers = map[string]Driver{}

// register is called from each driver's init() function.
// To remove a driver, simply delete its file and run `go mod tidy`.
func register(name string, d Driver) {
	drivers[name] = d
}

// New initializes the mailer specified in cfg.Driver (MAIL_MAILER).
func New(cfg config.Mail) (Mailer, error) {
	driver, ok := drivers[cfg.Driver]
	if !ok {
		names := make([]string, 0, len(drivers))
		for n := range drivers {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("unsupported MAIL_MAILER %q (available: %s)", cfg.Driver, strings.Join(names, ", "))
	}
	return driver(cfg)
}
