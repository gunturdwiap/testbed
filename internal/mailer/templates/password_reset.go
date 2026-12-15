package templates

import (
	_ "embed"
)

//go:embed user_welcome.tmpl
var passwordResetTmplSrc string

var (
	passwordTextTmpl = mustParseText("password_reset", passwordResetTmplSrc)
	passwordHTMLTmpl = mustParseHTML("password_reset", passwordResetTmplSrc)
)

type PasswordReset struct {
	Username           string
	PasswordResetToken string
}

func (t PasswordReset) Subject() (string, error) {
	return renderText(passwordTextTmpl, blockSubject, t)
}

func (t PasswordReset) PlainText() (string, error) {
	return renderText(passwordTextTmpl, blockPlainBody, t)
}

func (t PasswordReset) HTML() (string, error) {
	return renderHTML(passwordHTMLTmpl, blockHTMLBody, t)
}
