package mailer

import (
	"context"
	"fmt"
	"strings"
)

// Mailer is the central manager for sending emails.
type Mailer struct {
	driver      Driver
	defaultFrom Address
}

type Option func(*Mailer)

// WithDefaultFrom sets the default sender address if not specified in the Mailable.
func WithDefaultFrom(email, name string) Option {
	return func(m *Mailer) {
		m.defaultFrom = Address{Email: email, Name: name}
	}
}

// NewMailer creates a new Mailer instance with the specified Driver.
func NewMailer(driver Driver, opts ...Option) *Mailer {
	m := &Mailer{driver: driver}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

// Send dispatches the Mailable using the configured Driver.
func (m *Mailer) Send(ctx context.Context, mailable Mailable) error {
	msg := mailable.Build()

	if msg.From.Email == "" {
		if m.defaultFrom.Email == "" {
			return fmt.Errorf("mailer: no From address specified in Mailable or Mailer defaults")
		}
		msg.From = m.defaultFrom
	}

	if !hasValidRecipient(msg) {
		return fmt.Errorf("mailer: no recipients specified")
	}

	return m.driver.Send(ctx, msg)
}

// To mimics Laravel's Mail::to(user)->send(...) syntax.
func (m *Mailer) To(email, name string) *PendingMail {
	return &PendingMail{
		mailer: m,
		to:     Address{Email: email, Name: name},
	}
}

// PendingMail holds a recipient for deferred sending.
type PendingMail struct {
	mailer *Mailer
	to     Address
}

func (p *PendingMail) Send(ctx context.Context, mailable Mailable) error {
	msg := mailable.Build()

	// Prepend the To address from the PendingMail (only if it's not empty)
	if strings.TrimSpace(p.to.Email) != "" {
		msg.To = append([]Address{p.to}, msg.To...)
	}

	if msg.From.Email == "" {
		msg.From = p.mailer.defaultFrom
	}
	if msg.From.Email == "" {
		return fmt.Errorf("mailer: no From address specified")
	}

	if !hasValidRecipient(msg) {
		return fmt.Errorf("mailer: no recipients specified")
	}

	return p.mailer.driver.Send(ctx, msg)
}

// hasValidRecipient checks if the message has at least one non-empty email address.
func hasValidRecipient(msg *Message) bool {
	allAddrs := append(append(msg.To, msg.Cc...), msg.Bcc...)
	for _, addr := range allAddrs {
		if strings.TrimSpace(addr.Email) != "" {
			return true
		}
	}
	return false
}
