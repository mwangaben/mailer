package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net/smtp"
	"strings"
)

// Driver defines the contract for email transport mechanisms.
type Driver interface {
	Send(ctx context.Context, msg *Message) error
}

// --- Log Driver (For local development and testing) ---

type LogDriver struct {
	out io.Writer
}

func NewLogDriver(out io.Writer) *LogDriver {
	return &LogDriver{out: out}
}

func (d *LogDriver) Send(ctx context.Context, msg *Message) error {
	fmt.Fprintf(d.out, "========================================\n")
	fmt.Fprintf(d.out, "📧 NEW EMAIL\n")
	fmt.Fprintf(d.out, "To:      %s\n", formatAddresses(msg.To))
	fmt.Fprintf(d.out, "From:    %s <%s>\n", msg.From.Name, msg.From.Email)
	fmt.Fprintf(d.out, "Subject: %s\n", msg.Subject)
	fmt.Fprintf(d.out, "----------------------------------------\n")
	if msg.Text != "" {
		fmt.Fprintf(d.out, "%s\n", msg.Text)
	} else {
		fmt.Fprintf(d.out, "%s\n", msg.HTML)
	}
	fmt.Fprintf(d.out, "========================================\n")
	return nil
}

// --- SMTP Driver ---

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
}

type SMTPDriver struct {
	config SMTPConfig
	logger *slog.Logger
}

func NewSMTPDriver(cfg SMTPConfig, logger *slog.Logger) *SMTPDriver {
	return &SMTPDriver{config: cfg, logger: logger}
}

func (d *SMTPDriver) Send(ctx context.Context, msg *Message) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Build basic MIME headers
	body := fmt.Sprintf("From: %s <%s>\r\n", msg.From.Name, msg.From.Email)
	body += fmt.Sprintf("To: %s\r\n", formatAddresses(msg.To))
	body += fmt.Sprintf("Subject: %s\r\n", msg.Subject)
	body += "MIME-Version: 1.0\r\n"
	body += "Content-Type: text/html; charset=\"utf-8\"\r\n"
	body += "\r\n"
	body += msg.HTML

	addr := fmt.Sprintf("%s:%d", d.config.Host, d.config.Port)

	var auth smtp.Auth
	if d.config.Username != "" && d.config.Password != "" {
		auth = smtp.PlainAuth("", d.config.Username, d.config.Password, d.config.Host)
	}

	var err error
	if d.config.Port == 465 {
		// FIX: Port 465 requires Implicit TLS (SMTPS)
		err = d.sendImplicitTLS(addr, auth, msg.From.Email, extractEmails(msg.To), []byte(body))
	} else {
		// Port 587 (STARTTLS) or 25 (Plain) uses the standard library
		err = smtp.SendMail(addr, auth, msg.From.Email, extractEmails(msg.To), []byte(body))
	}

	if err != nil {
		d.logger.Error("SMTP send failed", "error", err)
		return err
	}

	d.logger.Info("Email sent via SMTP", "to", formatAddresses(msg.To))
	return nil
}

// sendImplicitTLS handles Port 465 (SMTPS) which requires a TLS handshake before SMTP commands.
func (d *SMTPDriver) sendImplicitTLS(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	tlsconfig := &tls.Config{
		ServerName: d.config.Host,
	}

	// 1. Establish a secure TLS connection immediately
	conn, err := tls.Dial("tcp", addr, tlsconfig)
	if err != nil {
		return fmt.Errorf("TLS dial failed: %w", err)
	}
	defer conn.Close()

	// 2. Create an SMTP client over the secure connection
	c, err := smtp.NewClient(conn, d.config.Host)
	if err != nil {
		return fmt.Errorf("SMTP client creation failed: %w", err)
	}
	defer c.Quit()

	// 3. Authenticate
	if auth != nil {
		if err = c.Auth(auth); err != nil {
			return fmt.Errorf("SMTP auth failed: %w", err)
		}
	}

	// 4. Set Sender and Recipients
	if err = c.Mail(from); err != nil {
		return fmt.Errorf("SMTP MAIL FROM failed: %w", err)
	}

	for _, rcpt := range to {
		if err = c.Rcpt(rcpt); err != nil {
			return fmt.Errorf("SMTP RCPT TO failed: %w", err)
		}
	}

	// 5. Send the email body
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA failed: %w", err)
	}

	_, err = w.Write(msg)
	if err != nil {
		return fmt.Errorf("SMTP write failed: %w", err)
	}

	err = w.Close()
	if err != nil {
		return fmt.Errorf("SMTP close failed: %w", err)
	}

	return nil
}

// --- Helpers ---

func formatAddresses(addrs []Address) string {
	var parts []string
	for _, a := range addrs {
		if a.Name != "" {
			parts = append(parts, fmt.Sprintf("%s <%s>", a.Name, a.Email))
		} else {
			parts = append(parts, a.Email)
		}
	}
	return strings.Join(parts, ", ")
}

func extractEmails(addrs []Address) []string {
	var emails []string
	for _, a := range addrs {
		emails = append(emails, a.Email)
	}
	return emails
}
