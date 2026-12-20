package main

import (
	"context"
	"embed"
	_ "io"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/mwangaben/mailer" // Replace with your actual module path
)

// 1. IMPORT THE VIEWS
// This directive bundles the files into the binary at compile time.
//
//go:embed views/emails/*.html
var emailTemplates embed.FS

// WelcomeEmail implements the Mailable interface
type WelcomeEmail struct {
	mailer.BaseMailable
	UserName  string
	VerifyURL string
}

func NewWelcomeEmail(name, url string) *WelcomeEmail {
	return &WelcomeEmail{
		UserName:  name,
		VerifyURL: url,
	}
}

func (e *WelcomeEmail) Build() *mailer.Message {
	// Read the imported HTML file from memory
	tplBytes, err := emailTemplates.ReadFile("views/emails/welcome.html")
	if err != nil {
		// Fallback if the file somehow isn't found
		e.Subject("Error").View("<h1>Template missing</h1>", nil)
		return e.Message()
	}

	// Data to inject into the {{.Variables}} in the HTML
	data := map[string]interface{}{
		"UserName":  e.UserName,
		"VerifyURL": e.VerifyURL,
		"AppName":   "Go Laravel App",
		"Year":      time.Now().Year(),
	}

	e.Subject("Welcome to the platform!").
		View(string(tplBytes), data) // Pass the HTML string to our BaseMailable

	return e.Message()
}

func main() {
	_ = godotenv.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	mail, err := mailer.NewFromEnv(os.Stdout, logger)
	if err != nil {
		logger.Error("Failed to initialize mailer", "error", err)
		os.Exit(1)
	}

	// Create the Mailable with user data
	email := NewWelcomeEmail(
		"Benedict",
		"https://myapp.com/verify?token=abc123xyz",
	)

	// Send it!
	err = mail.To("mwangaben@gmail.com", "Benedict").Send(context.Background(), email)
	if err != nil {
		logger.Error("Failed to send email", "error", err)
		os.Exit(1)
	}

	logger.Info("✅ Styled email sent successfully!")
}
