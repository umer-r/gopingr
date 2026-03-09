package providers

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/smtp"
)

var emailTemplateDown string = "email_down.tmpl"

type SMTPConfig struct {
	Host         string
	Port         int
	AuthRequired bool
	Username     string
	Password     string
	From         string
	To           string
}

type SMTPProvider struct {
	cfg    SMTPConfig
	logger *slog.Logger
	auth   smtp.Auth
}

func NewSMTPSender(cfg SMTPConfig, logger *slog.Logger) *SMTPProvider {
	var auth smtp.Auth
	if cfg.AuthRequired {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}
	return &SMTPProvider{
		cfg:    cfg,
		logger: logger,
		auth:   auth,
	}
}

func (s *SMTPProvider) Send(ctx context.Context, data any) error {
	body, err := RenderTemplate(emailTemplateDown, data)
	if err != nil {
		return fmt.Errorf("render template: %w", err)
	}

	subject := s.renderSubject(data)

	var msg bytes.Buffer
	msg.WriteString(fmt.Sprintf("From: %s\r\n", s.cfg.From))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", s.cfg.To))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-version: 1.0;\r\n")
	msg.WriteString("Content-Type: text/html; charset=\"UTF-8\";\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body)

	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)

	if s.cfg.AuthRequired {
		err = smtp.SendMail(addr, s.auth, s.cfg.From, []string{s.cfg.To}, msg.Bytes())
	} else {
		err = smtp.SendMail(addr, nil, s.cfg.From, []string{s.cfg.To}, msg.Bytes())
	}

	if err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	s.logger.Info("email alert sent")
	return nil
}

func (s *SMTPProvider) renderSubject(data any) string {
	return fmt.Sprintf("Service Alert: %s", data.(map[string]interface{})["Name"])
}

func (s *SMTPProvider) Name() string {
	return "smtp"
}
