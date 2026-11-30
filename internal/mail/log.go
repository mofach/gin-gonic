package mail

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/mofach/gin-gonic/internal/config"
)

type logMailer struct {
	from string
}

func init() {
	register("log", func(cfg config.Mail) (Mailer, error) {
		from := cfg.FromAddress
		if cfg.FromName != "" {
			from = fmt.Sprintf("%s <%s>", cfg.FromName, cfg.FromAddress)
		}
		return &logMailer{from: from}, nil
	})
}

func (l *logMailer) Send(_ context.Context, msg Message) error {
	var sb strings.Builder
	sb.WriteString("\n========== [MAIL LOG] ==========\n")
	sb.WriteString(fmt.Sprintf("From:    %s\n", l.from))
	sb.WriteString(fmt.Sprintf("To:      %s\n", strings.Join(msg.To, ", ")))
	if len(msg.Cc) > 0 {
		sb.WriteString(fmt.Sprintf("Cc:      %s\n", strings.Join(msg.Cc, ", ")))
	}
	if len(msg.Bcc) > 0 {
		sb.WriteString(fmt.Sprintf("Bcc:     %s\n", strings.Join(msg.Bcc, ", ")))
	}
	sb.WriteString(fmt.Sprintf("Subject: %s\n", msg.Subject))
	sb.WriteString(fmt.Sprintf("Format:  %s\n", map[bool]string{true: "HTML", false: "Plain Text"}[msg.IsHTML]))
	if len(msg.Attachments) > 0 {
		names := make([]string, len(msg.Attachments))
		for i, a := range msg.Attachments {
			names[i] = a.Filename
		}
		sb.WriteString(fmt.Sprintf("Attachments: %s\n", strings.Join(names, ", ")))
	}
	sb.WriteString("--------------------------------\n")
	sb.WriteString(msg.Body)
	sb.WriteString("\n================================\n")

	log.Print(sb.String())
	return nil
}
