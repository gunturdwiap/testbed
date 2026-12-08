package mailer

import (
	"bytes"
	"embed"
	"fmt"
	ht "html/template"
	"io/fs"
	"path"
	tt "text/template"
	"time"

	"github.com/wneessen/go-mail"
)

//go:embed "templates"
var templateFS embed.FS

const (
	blockSubject   = "subject"
	blockPlainBody = "plainBody"
	blockHTMLBody  = "htmlBody"
)

type compiledTemplate struct {
	text *tt.Template
	html *ht.Template
}

type Mailer struct {
	client    *mail.Client
	sender    string
	templates map[string]compiledTemplate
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

	compiled, err := loadTemplates()
	if err != nil {
		return nil, err
	}

	return &Mailer{
		client:    client,
		sender:    sender,
		templates: compiled,
	}, nil
}

func loadTemplates() (map[string]compiledTemplate, error) {
	matches, err := fs.Glob(templateFS, "templates/*.tmpl")
	if err != nil {
		return nil, fmt.Errorf("glob templates: %w", err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no email templates found in templates/*.tmpl")
	}

	out := make(map[string]compiledTemplate, len(matches))

	for _, filePath := range matches {
		fileName := path.Base(filePath)

		textTmpl, err := tt.New("").Option("missingkey=error").ParseFS(templateFS, filePath)
		if err != nil {
			return nil, fmt.Errorf("parse text template %s: %w", fileName, err)
		}

		htmlTmpl, err := ht.New("").Option("missingkey=error").ParseFS(templateFS, filePath)
		if err != nil {
			return nil, fmt.Errorf("parse html template %s: %w", fileName, err)
		}

		for _, block := range []string{blockSubject, blockPlainBody} {
			if textTmpl.Lookup(block) == nil {
				return nil, fmt.Errorf("template %s missing text block %q", fileName, block)
			}
		}
		if htmlTmpl.Lookup(blockHTMLBody) == nil {
			return nil, fmt.Errorf("template %s missing html block %q", fileName, blockHTMLBody)
		}

		out[fileName] = compiledTemplate{
			text: textTmpl,
			html: htmlTmpl,
		}
	}

	return out, nil
}

func (m *Mailer) Send(recipient string, fileName string, data any) error {
	compiled, ok := m.templates[fileName]
	if !ok {
		return fmt.Errorf("unknown email template %q", fileName)
	}

	subject := new(bytes.Buffer)
	if err := compiled.text.ExecuteTemplate(subject, blockSubject, data); err != nil {
		return err
	}

	plainBody := new(bytes.Buffer)
	if err := compiled.text.ExecuteTemplate(plainBody, blockPlainBody, data); err != nil {
		return err
	}

	htmlBody := new(bytes.Buffer)
	if err := compiled.html.ExecuteTemplate(htmlBody, blockHTMLBody, data); err != nil {
		return err
	}

	msg := mail.NewMsg()
	if err := msg.To(recipient); err != nil {
		return err
	}
	if err := msg.From(m.sender); err != nil {
		return err
	}

	msg.Subject(subject.String())
	msg.SetBodyString(mail.TypeTextPlain, plainBody.String())
	msg.AddAlternativeString(mail.TypeTextHTML, htmlBody.String())

	var sendErr error
	for i := range 3 {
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
