package mailer

import (
	"bytes"
	"html/template"
)

// Address represents an email address with an optional name.
type Address struct {
	Email string
	Name  string
}

// Attachment represents a file attached to the email.
type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Message holds the final compiled email payload.
type Message struct {
	From        Address
	ReplyTo     []Address
	To          []Address
	Cc          []Address
	Bcc         []Address
	Subject     string
	HTML        string
	Text        string
	Attachments []Attachment
}

// Mailable is the interface that all email classes must implement.
type Mailable interface {
	Build() *Message
}

// BaseMailable provides the fluent API for building emails.
// Users MUST embed this struct in their custom Mailable implementations.
type BaseMailable struct {
	msg Message // Stored by value to avoid nil pointer panics
}

func (b *BaseMailable) From(email, name string) *BaseMailable {
	b.msg.From = Address{Email: email, Name: name}
	return b
}

func (b *BaseMailable) To(email, name string) *BaseMailable {
	b.msg.To = append(b.msg.To, Address{Email: email, Name: name})
	return b
}

func (b *BaseMailable) Cc(email, name string) *BaseMailable {
	b.msg.Cc = append(b.msg.Cc, Address{Email: email, Name: name})
	return b
}

func (b *BaseMailable) Bcc(email, name string) *BaseMailable {
	b.msg.Bcc = append(b.msg.Bcc, Address{Email: email, Name: name})
	return b
}

func (b *BaseMailable) Subject(subject string) *BaseMailable {
	b.msg.Subject = subject
	return b
}

// View parses an HTML template string and executes it with the provided data.
func (b *BaseMailable) View(tplString string, data any) *BaseMailable {
	t, err := template.New("email").Parse(tplString)
	if err != nil {
		b.msg.HTML = "Template Parse Error: " + err.Error()
		return b
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		b.msg.HTML = "Template Execute Error: " + err.Error()
		return b
	}
	b.msg.HTML = buf.String()
	return b
}

// TextView parses a plain text template string.
func (b *BaseMailable) TextView(tplString string, data any) *BaseMailable {
	t, err := template.New("text").Parse(tplString)
	if err != nil {
		b.msg.Text = "Template Parse Error: " + err.Error()
		return b
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		b.msg.Text = "Template Execute Error: " + err.Error()
		return b
	}
	b.msg.Text = buf.String()
	return b
}

func (b *BaseMailable) Attach(filename string, data []byte) *BaseMailable {
	b.msg.Attachments = append(b.msg.Attachments, Attachment{
		Filename: filename,
		Data:     data,
	})
	return b
}

// Message returns the underlying built message.
func (b *BaseMailable) Message() *Message {
	return &b.msg
}
