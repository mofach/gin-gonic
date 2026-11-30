package mail

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	gomail "github.com/wneessen/go-mail"

	"github.com/mofach/gin-gonic/internal/config"
)

type smtpMailer struct {
	client      *gomail.Client
	fromAddress string
	fromName    string
}

func init() {
	register("smtp", func(cfg config.Mail) (Mailer, error) {
		opts := []gomail.Option{
			gomail.WithPort(cfg.Port),
		}

		if cfg.Username != "" && cfg.Password != "" {
			opts = append(opts,
				gomail.WithSMTPAuth(gomail.SMTPAuthPlain),
				gomail.WithUsername(cfg.Username),
				gomail.WithPassword(cfg.Password),
			)
		}

		switch strings.ToLower(cfg.Encryption) {
		case "ssl", "tls":
			opts = append(opts, gomail.WithSSL())
		case "starttls":
			opts = append(opts, gomail.WithTLSPolicy(gomail.TLSMandatory))
		case "none":
			opts = append(opts, gomail.WithTLSPolicy(gomail.NoTLS))
		default:
			opts = append(opts, gomail.WithTLSPolicy(gomail.TLSOpportunistic))
		}

		client, err := gomail.NewClient(cfg.Host, opts...)
		if err != nil {
			return nil, fmt.Errorf("mail smtp client: %w", err)
		}

		return &smtpMailer{
			client:      client,
			fromAddress: cfg.FromAddress,
			fromName:    cfg.FromName,
		}, nil
	})
}

func (s *smtpMailer) Send(ctx context.Context, msg Message) error {
	m := gomail.NewMsg()

	var err error
	if s.fromName != "" {
		err = m.FromFormat(s.fromName, s.fromAddress)
	} else {
		err = m.From(s.fromAddress)
	}
	if err != nil {
		return fmt.Errorf("mail from: %w", err)
	}

	if err := m.To(msg.To...); err != nil {
		return fmt.Errorf("mail to: %w", err)
	}
	if len(msg.Cc) > 0 {
		if err := m.Cc(msg.Cc...); err != nil {
			return fmt.Errorf("mail cc: %w", err)
		}
	}
	if len(msg.Bcc) > 0 {
		if err := m.Bcc(msg.Bcc...); err != nil {
			return fmt.Errorf("mail bcc: %w", err)
		}
	}

	m.Subject(msg.Subject)

	if msg.IsHTML {
		m.SetBodyString(gomail.TypeTextHTML, msg.Body)
	} else {
		m.SetBodyString(gomail.TypeTextPlain, msg.Body)
	}

	for _, a := range msg.Attachments {
		m.AttachReader(a.Filename, bytes.NewReader(a.Content))
	}

	return s.client.DialAndSendWithContext(ctx, m)
}
