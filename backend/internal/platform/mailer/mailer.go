// Package mailer sends emails over SMTP.
package mailer

import (
	"bytes"
	"context"
	"fmt"

	"github.com/wneessen/go-mail"

	"instantevent/internal/platform/config"
)

type Message struct {
	To, Subject, HTML, Text string
	Images                  []Image
}

// Image is shown in the HTML part with src="cid:ID".
type Image struct {
	ID  string
	PNG []byte
}

type Mailer interface {
	Send(ctx context.Context, m Message) error
}

type SMTP struct {
	client *mail.Client
	from   string
}

func NewSMTP(cfg config.Mail) (*SMTP, error) {
	policy := mail.TLSMandatory
	if cfg.TLS == "none" {
		policy = mail.NoTLS
	}
	opts := []mail.Option{mail.WithPort(cfg.Port), mail.WithTLSPolicy(policy)}
	if cfg.Username != "" {
		opts = append(opts, mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
			mail.WithUsername(cfg.Username), mail.WithPassword(cfg.Password))
	}
	client, err := mail.NewClient(cfg.Host, opts...)
	if err != nil {
		return nil, fmt.Errorf("create SMTP client: %w", err)
	}
	return &SMTP{client: client, from: cfg.From}, nil
}

func (s *SMTP) Send(ctx context.Context, m Message) error {
	msg := mail.NewMsg()
	if err := msg.From(s.from); err != nil {
		return fmt.Errorf("set sender: %w", err)
	}
	if err := msg.To(m.To); err != nil {
		return fmt.Errorf("set recipient: %w", err)
	}
	msg.Subject(m.Subject)
	msg.SetBodyString(mail.TypeTextPlain, m.Text)
	msg.AddAlternativeString(mail.TypeTextHTML, m.HTML)
	for _, i := range m.Images {
		if err := msg.EmbedReader(i.ID+".png", bytes.NewReader(i.PNG), mail.WithFileContentID(i.ID)); err != nil {
			return fmt.Errorf("embed image: %w", err)
		}
	}
	if err := s.client.DialAndSendWithContext(ctx, msg); err != nil {
		return fmt.Errorf("send email: %w", err)
	}
	return nil
}
