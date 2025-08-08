package i18n2

import (
	"bytes"
	"text/template"
)

type Template struct {
	Templates      *template.Template
	OnExecuteError func(err error)
}

func NewTemplate(
	Templates *template.Template,
	onExecuteError func(err error),
) *Template {
	return &Template{
		Templates:      Templates,
		OnExecuteError: onExecuteError,
	}
}

func (t Template) Translate(key string, arguments any) string {

	buffer := &bytes.Buffer{}
	err := t.Templates.ExecuteTemplate(buffer, string(key), arguments)
	if err != nil {

		t.OnExecuteError(err)
		return string(key)

	}

	return buffer.String()
}
