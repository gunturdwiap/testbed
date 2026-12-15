package templates

import (
	_ "embed"
)

//go:embed user_welcome.tmpl
var welcomeTmplSrc string

var (
	welcomeTextTmpl = mustParseText("welcome", welcomeTmplSrc)
	welcomeHTMLTmpl = mustParseHTML("welcome", welcomeTmplSrc)
)

type UserWelcome struct {
	Username        string
	ActivationToken string
}

func (t UserWelcome) Subject() (string, error) {
	return renderText(welcomeTextTmpl, blockSubject, t)
}

func (t UserWelcome) PlainText() (string, error) {
	return renderText(welcomeTextTmpl, blockPlainBody, t)
}

func (t UserWelcome) HTML() (string, error) {
	return renderHTML(welcomeHTMLTmpl, blockHTMLBody, t)
}
