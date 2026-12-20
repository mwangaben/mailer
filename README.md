# 📬 Go Mailer

A lightweight, expressive, and Laravel-inspired email sending package for Go.

Instead of wrestling with complex SMTP configurations and boilerplate code, `mailer` provides a clean, fluent API to build and send emails. It features environment-aware driver switching, support for modern secure SMTP (like Gmail's Port 465), and seamless integration with Go's `embed` package for zero-dependency HTML templates.

## ✨ Features

- **Laravel-Style API:** Build emails using an elegant, chainable syntax (`To()`, `Subject()`, `View()`).
- **Environment-Aware:** Automatically switches between `Log`, `SMTP`, and `Implicit TLS` drivers based on your `.env` file.
- **Gmail & Mailhog Ready:** Full support for local testing (Mailhog/Mailpit) and production SMTP (including Gmail's strict Port 465 Implicit TLS).
- **Embedded Templates:** Use Go's `//go:embed` to compile your HTML email templates directly into your binary.
- **Context-Aware:** Respects `context.Context` for graceful timeouts and cancellation.
- **Zero Boilerplate:** Just embed `BaseMailable` and write your logic.

## 📦 Installation

Requires **Go 1.21** or higher.

```bash
go get github.com/mwangaben/mailer
go get github.com/joho/godotenv # For .env file support
```

## 🚀 Quick Start

### 1. Define your Mailable
Create a struct that embeds `mailer.BaseMailable`. This gives you instant access to the fluent builder methods.

```go
package emails

import (
	"time"
	"github.com/mwangaben/mailer"
)

type WelcomeEmail struct {
	mailer.BaseMailable
	UserName  string
	VerifyURL string
}

func NewWelcomeEmail(name, url string) *WelcomeEmail {
	return &WelcomeEmail{UserName: name, VerifyURL: url}
}

func (e *WelcomeEmail) Build() *mailer.Message {
	tpl := `<h1>Welcome, {{.UserName}}!</h1><p>Click <a href="{{.VerifyURL}}">here</a> to verify.</p>`

	e.Subject("Welcome to our platform!").
		View(tpl, map[string]interface{}{
			"UserName":  e.UserName,
			"VerifyURL": e.VerifyURL,
			"Year":      time.Now().Year(),
		})

	return e.Message()
}
```

### 2. Send the Email
Initialize the mailer from your environment and dispatch the email.

```go
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/mwangaben/mailer"
	"yourproject/emails"
)

func main() {
	_ = godotenv.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	// Automatically builds the correct driver based on MAIL_MAILER in .env
	mail, err := mailer.NewFromEnv(os.Stdout, logger)
	if err != nil {
		logger.Error("Mailer init failed", "error", err)
		os.Exit(1)
	}

	email := emails.NewWelcomeEmail("John Doe", "https://app.com/verify?token=123")

	// Send using Laravel's Mail::to() equivalent syntax
	err = mail.To("john@example.com", "John Doe").Send(context.Background(), email)
	if err != nil {
		logger.Error("Send failed", "error", err)
	}
}
```

## ⚙️ Environment Configuration

The `NewFromEnv` function reads your environment variables to configure the mailer. Create a `.env` file in your project root:

### For Local Development (Console Log)
```env
MAIL_MAILER=log
MAIL_FROM_ADDRESS="hello@localhost.com"
MAIL_FROM_NAME="My Go App"
```

### For Local Testing (Mailhog / Mailpit)
```env
MAIL_MAILER=smtp
MAIL_HOST=localhost
MAIL_PORT=1025
MAIL_USERNAME=null
MAIL_PASSWORD=null
MAIL_FROM_ADDRESS="hello@localhost.com"
MAIL_FROM_NAME="My Go App"
```

### For Production (Gmail / SMTP)
> 🚨 **Note:** For Gmail, you **must** use a 16-character [Google App Password](https://myaccount.google.com/apppasswords), not your standard account password. Port 465 automatically triggers Implicit TLS (SMTPS).

```env
MAIL_MAILER=smtp
MAIL_HOST=smtp.gmail.com
MAIL_PORT=465
MAIL_USERNAME=your-email@gmail.com
MAIL_PASSWORD="abcd efgh ijkl mnop"
MAIL_FROM_ADDRESS="your-email@gmail.com"
MAIL_FROM_NAME="My Go App"
```

## 🎨 HTML Templates with `go:embed`

To avoid deploying a separate `views` folder with your compiled binary, use Go's `embed` package to bundle your HTML templates directly into the executable.

**views/emails/welcome.html**
```html
<!DOCTYPE html>
<html>
<body style="font-family: sans-serif;">
    <h1>Hello, {{.UserName}}</h1>
    <p>Your account is ready.</p>
</body>
</html>
```

**In your Go code:**
```go
import "embed"

//go:embed views/emails/*.html
var emailTemplates embed.FS

func (e *WelcomeEmail) Build() *mailer.Message {
    // Read the bundled HTML file
    tplBytes, _ := emailTemplates.ReadFile("views/emails/welcome.html")
    
    e.Subject("Welcome!").View(string(tplBytes), e.Data)
    return e.Message()
}
```

## 🧰 BaseMailable Helper Methods

By embedding `mailer.BaseMailable`, your `Build()` method gets access to these helpers:

```go
// Recipients & Routing
e.From("sender@app.com", "App Name")
e.To("user@app.com", "User Name")
e.Cc("admin@app.com", "Admin")
e.Bcc("archive@app.com", "Archive")

// Content
e.Subject("Your Subject Line")
e.View("<h1>HTML Template {{.Var}}</h1>", dataMap)
e.TextView("Plain text fallback {{.Var}}", dataMap)

// Attachments
e.Attach("invoice.pdf", pdfBytes)

// Output
msg := e.Message() // Returns the compiled *mailer.Message
```

## 🧪 Testing

Because the `LogDriver` simply writes to an `io.Writer`, testing your email logic is trivial. You don't need to mock SMTP servers; just capture the output buffer.

```go
func TestWelcomeEmail(t *testing.T) {
    var buf bytes.Buffer
    driver := mailer.NewLogDriver(&buf)
    mail := mailer.NewMailer(driver, mailer.WithDefaultFrom("test@app.com", "Test"))

    email := emails.NewWelcomeEmail("Jane", "https://app.com")
    err := mail.Send(context.Background(), email)
    
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    output := buf.String()
    if !strings.Contains(output, "Welcome, Jane!") {
        t.Errorf("expected rendered template in output, got: %s", output)
    }
}
```


#### More Examples
#### Using variables in email view files
```go
// Simulates a User record fetched from your database
type User struct {
    ID        int
    FirstName string
    LastName  string
    Email     string
    IsPremium bool
}

// Simulates an Invoice record
type Invoice struct {
    Number    string
    Total     string
    DueDate   string
    LineItems []string
}
```

#### 2. Pass the Data into the Mailable
###### In your Build() method, create a wrapper struct (or map) that holds all the data the email needs, and pass it to .View().

```go
type InvoiceEmail struct {
    mailer.BaseMailable
    User    User
    Invoice Invoice
}

func (e *InvoiceEmail) Build() *mailer.Message {
    // Read your HTML template
    tplBytes, _ := emailTemplates.ReadFile("views/emails/invoice.html")

    // Pass the structs directly! 
    // Go's template engine will automatically expose their public fields.
    e.Subject(fmt.Sprintf("Invoice %s for %s", e.Invoice.Number, e.User.FirstName)).
        View(string(tplBytes), map[string]any{
            "User":    e.User,
            "Invoice": e.Invoice,
            "Year":    time.Now().Year(),
        })

    return e.Message()
}
```

#### 3. Use the Data in your HTML Template (views/emails/invoice.html)
###### Inside your HTML, you can access the struct fields using {{.ObjectName.FieldName}}. You can even use if/else logic and loops directly in the HTML
```go
<!DOCTYPE html>
<html>
<body style="font-family: sans-serif; color: #333;">
    
    <!-- 1. Basic Variable Injection -->
    <h1>Hello, {{.User.FirstName}} {{.User.LastName}}!</h1>
    <p>Thank you for being a 
        <!-- 2. Conditional Logic (If/Else) -->
        {{if .User.IsPremium}}
            <strong style="color: gold;">Premium</strong>
        {{else}}
            Standard
        {{end}}
        member.
    </p>

    <hr>

    <!-- 3. Nested Object Access -->
    <h2>Invoice #{{.Invoice.Number}}</h2>
    <p><strong>Total Due:</strong> {{.Invoice.Total}}</p>
    <p><strong>Due Date:</strong> {{.Invoice.DueDate}}</p>

    <h3>Line Items:</h3>
    <ul>
        <!-- 4. Looping over Arrays/Slices -->
        {{range .Invoice.LineItems}}
            <li>{{.}}</li>
        {{else}}
            <li>No items found.</li>
        {{end}}
    </ul>

    <footer>
        <p>&copy; {{.Year}} MyApp Inc.</p>
    </footer>
</body>
</html>
```

##### 4. How to call it in your Application

```go
func main() {
    // 1. Fetch data from your Database / API
    dbUser := User{
        ID:        42,
        FirstName: "Benedict",
        LastName:  "Mwanga",
        Email:     "benedict@example.com",
        IsPremium: true,
    }

    dbInvoice := Invoice{
        Number:    "INV-2026-001",
        Total:     "$499.00",
        DueDate:   "Jan 15, 2026",
        LineItems: []string{"Pro Plan Subscription", "Priority Support Add-on"},
    }

    // 2. Build and Send
    email := &InvoiceEmail{
        User:    dbUser,
        Invoice: dbInvoice,
    }

    err := mail.To(dbUser.Email, dbUser.FirstName).Send(context.Background(), email)
}
```


## 📄 License

MIT License. Feel free to use, modify, and distribute in your personal and commercial projects.