package emails

import (
	"github.com/mwangaben/example/models"
	"github.com/mwangaben/mailer"
)

type WelcomeEmail struct {
	mailer.BaseMailable
	User *models.User
}

func NewWelcomeEmail(u *models.User) *WelcomeEmail {
	return &WelcomeEmail{User: u}
}

func (e *WelcomeEmail) Build() *mailer.Message {
	// You can load templates from files using os.ReadFile or embed.FS in production
	tpl := `<h1>Hello {{.Name}}</h1><p>Your account is ready.</p>`

	e.To(e.User.Email, e.User.Name).
		Subject("Welcome to the App!").
		View(tpl, e.User).
		Attach("welcome.pdf", []byte("PDF DATA HERE"))

	return e.Message()
}
