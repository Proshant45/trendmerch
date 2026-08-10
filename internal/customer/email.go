package customer

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"
)

type EmailSender interface {
	SendRegistrationOTP(ctx context.Context, email, name, otp string) error
	SendPasswordResetOTP(ctx context.Context, email, name, otp string) error
}

type SMTPConfig struct {
	Host, Username, Password, FromAddress, FromName, TLSMode string
	Port                                                     int
	Timeout                                                  time.Duration
}

type SMTPSender struct{ cfg SMTPConfig }

func NewSMTPSender(cfg SMTPConfig) *SMTPSender { return &SMTPSender{cfg: cfg} }

func (s *SMTPSender) SendRegistrationOTP(ctx context.Context, email, name, otp string) error {
	return s.send(ctx, email, "Verify your TrendMerch account", name,
		"Your TrendMerch verification code is "+otp+". It expires in 5 minutes.")
}

func (s *SMTPSender) SendPasswordResetOTP(ctx context.Context, email, name, otp string) error {
	return s.send(ctx, email, "Reset your TrendMerch password", name,
		"Your TrendMerch password reset code is "+otp+". It expires in 5 minutes.")
}

func (s *SMTPSender) send(ctx context.Context, to, subject, name, body string) error {
	addr := net.JoinHostPort(s.cfg.Host, fmt.Sprintf("%d", s.cfg.Port))
	dialer := net.Dialer{Timeout: s.cfg.Timeout}
	var conn net.Conn
	var err error
	if strings.EqualFold(s.cfg.TLSMode, "implicit") {
		conn, err = tls.DialWithDialer(&dialer, "tcp", addr, &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12})
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("connect smtp: %w", err)
	}
	defer conn.Close()
	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return fmt.Errorf("start smtp: %w", err)
	}
	defer client.Close()
	if strings.EqualFold(s.cfg.TLSMode, "starttls") {
		if err := client.StartTLS(&tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}
	if s.cfg.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)); err != nil {
			return fmt.Errorf("smtp authenticate: %w", err)
		}
	}
	fromHeader := s.cfg.FromAddress
	if s.cfg.FromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", s.cfg.FromName, s.cfg.FromAddress)
	}
	html := "<p>Hello " + htmlEscape(name) + ",</p><p>" + htmlEscape(body) + "</p>"
	boundary := "trendmerch-auth-boundary"
	message := strings.Join([]string{
		"From: " + fromHeader, "To: " + to, "Subject: " + subject,
		"MIME-Version: 1.0", "Content-Type: multipart/alternative; boundary=" + boundary, "",
		"--" + boundary, "Content-Type: text/plain; charset=UTF-8", "", body, "",
		"--" + boundary, "Content-Type: text/html; charset=UTF-8", "", html, "",
		"--" + boundary + "--", "",
	}, "\r\n")
	if err := client.Mail(s.cfg.FromAddress); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err = w.Write([]byte(message)); err != nil {
		_ = w.Close()
		return err
	}
	return w.Close()
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&#39;")
	return r.Replace(s)
}
