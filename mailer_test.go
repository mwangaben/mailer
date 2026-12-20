package mailer

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// --- Mock Mailable (Laravel Style) ---

type User struct {
	Name  string
	Email string
}

type WelcomeEmail struct {
	BaseMailable // Embedding gives us To(), Subject(), View(), etc.
	User         User
}

func NewWelcomeEmail(u User) *WelcomeEmail {
	return &WelcomeEmail{User: u}
}

func (e *WelcomeEmail) Build() *Message {
	tpl := `<h1>Welcome, {{.Name}}!</h1><p>We are glad to have you on board.</p>`

	e.To(e.User.Email, e.User.Name).
		Subject("Welcome to our platform").
		View(tpl, e.User)

	return e.Message()
}

// --- Tests ---

func TestMailer_Send_WithLogDriver(t *testing.T) {
	var buf bytes.Buffer
	driver := NewLogDriver(&buf)
	mailer := NewMailer(driver, WithDefaultFrom("system@app.com", "App System"))

	user := User{Name: "John Doe", Email: "john@example.com"}
	email := NewWelcomeEmail(user)

	err := mailer.Send(context.Background(), email)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "To:      John Doe <john@example.com>") {
		t.Errorf("expected To address in output, got: %s", output)
	}
	if !strings.Contains(output, "From:    App System <system@app.com>") {
		t.Errorf("expected default From address in output, got: %s", output)
	}
	if !strings.Contains(output, "<h1>Welcome, John Doe!</h1>") {
		t.Errorf("expected rendered HTML template in output, got: %s", output)
	}
}

func TestMailer_To_PendingMail(t *testing.T) {
	var buf bytes.Buffer
	driver := NewLogDriver(&buf)
	mailer := NewMailer(driver, WithDefaultFrom("system@app.com", "App System"))

	// Mimics: Mail::to("jane@example.com", "Jane")->send(new WelcomeEmail())
	email := &WelcomeEmail{} // Notice we don't set the To address inside the struct
	email.Subject("Hello Jane").View("<p>Hi Jane</p>", nil)

	err := mailer.To("jane@example.com", "Jane Smith").Send(context.Background(), email)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(buf.String(), "To:      Jane Smith <jane@example.com>") {
		t.Errorf("expected PendingMail To address in output, got: %s", buf.String())
	}
}

func TestMailer_MissingRecipients(t *testing.T) {
	driver := NewLogDriver(&bytes.Buffer{})
	mailer := NewMailer(driver, WithDefaultFrom("system@app.com", "App System"))

	email := &WelcomeEmail{}
	email.Subject("No recipients").View("<p>Test</p>", nil)

	err := mailer.Send(context.Background(), email)
	if err == nil {
		t.Fatal("expected error for missing recipients, got nil")
	}
	if !strings.Contains(err.Error(), "no recipients specified") {
		t.Errorf("unexpected error message: %v", err)
	}
}
