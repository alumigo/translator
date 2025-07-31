package i18n2

import (
	"bytes"
	"text/template"
)

type Template[Key ~string] struct {
	Templates      *template.Template
	OnExecuteError func(err error)
}

func NewTemplate[Key ~string](
	Templates *template.Template,
	onExecuteError func(err error),
) *Template[Key] {
	return &Template[Key]{
		Templates:      Templates,
		OnExecuteError: onExecuteError,
	}
}

func (t Template[Key]) Translate(key Key, arguments any) string {

	buffer := &bytes.Buffer{}
	err := t.Templates.ExecuteTemplate(buffer, string(key), arguments)
	if err != nil {

		t.OnExecuteError(err)
		return string(key)

	}

	return buffer.String()
}
