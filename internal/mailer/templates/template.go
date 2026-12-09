package templates

import (
	"bytes"
	"fmt"
	ht "html/template"
	tt "text/template"
)

const (
	blockSubject   = "subject"
	blockPlainBody = "plainBody"
	blockHTMLBody  = "htmlBody"
)

type Template interface {
	Subject() (string, error)
	HTML() (string, error)
	PlainText() (string, error)
}

func mustParseText(name, src string) *tt.Template {
	tmpl, err := tt.New(name).Option("missingkey=error").Parse(src)
	if err != nil {
		panic(fmt.Sprintf("parse text template %s: %v", name, err))
	}
	for _, block := range []string{"subject", "plainBody"} {
		if tmpl.Lookup(block) == nil {
			panic(fmt.Sprintf("template %s missing block %q", name, block))
		}
	}
	return tmpl
}

func mustParseHTML(name, src string) *ht.Template {
	tmpl, err := ht.New(name).Option("missingkey=error").Parse(src)
	if err != nil {
		panic(fmt.Sprintf("parse html template %s: %v", name, err))
	}
	if tmpl.Lookup("htmlBody") == nil {
		panic(fmt.Sprintf("template %s missing block \"htmlBody\"", name))
	}
	return tmpl
}

func renderText(tmpl *tt.Template, block string, data any) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, block, data); err != nil {
		return "", fmt.Errorf("render text block %q: %w", block, err)
	}
	return buf.String(), nil
}

func renderHTML(tmpl *ht.Template, block string, data any) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, block, data); err != nil {
		return "", fmt.Errorf("render html block %q: %w", block, err)
	}
	return buf.String(), nil
}
