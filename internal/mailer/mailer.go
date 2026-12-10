package mailer

import (
	"context"
	"time"

	"github.com/wneessen/go-mail"
)

type template interface {
	Subject() (string, error)
	HTML() (string, error)
	PlainText() (string, error)
}

type Mailer struct {
	client *mail.Client
	sender string
}

func New(host string, port int, username, password, sender string) (*Mailer, error) {
	client, err := mail.NewClient(
		host,
		mail.WithSMTPAuth(mail.SMTPAuthLogin),
		mail.WithPort(port),
		mail.WithUsername(username),
		mail.WithPassword(password),
		mail.WithTimeout(5*time.Second),
		// TODO: enable TLS for production
		mail.WithTLSPolicy(mail.NoTLS),
	)
	if err != nil {
		return nil, err
	}

	return &Mailer{
		client: client,
		sender: sender,
	}, nil
}

func (m *Mailer) Send(ctx context.Context, recipient string, tmpl template) error {
	subject, err := tmpl.Subject()
	if err != nil {
		return err
	}

	plainBody, err := tmpl.PlainText()
	if err != nil {
		return err
	}

	htmlBody, err := tmpl.HTML()
	if err != nil {
		return err
	}

	msg := mail.NewMsg()
	if err := msg.To(recipient); err != nil {
		return err
	}
	if err := msg.From(m.sender); err != nil {
		return err
	}

	msg.Subject(subject)
	msg.SetBodyString(mail.TypeTextPlain, plainBody)
	msg.AddAlternativeString(mail.TypeTextHTML, htmlBody)

	var sendErr error
	for i := range 3 {
		if err := ctx.Err(); err != nil {
			return err
		}
		sendErr = m.client.DialAndSend(msg)
		if sendErr == nil {
			return nil
		}
		if i < 2 {
			time.Sleep(500 * time.Millisecond)
		}
	}

	return sendErr
}
