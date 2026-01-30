package translatable

import (
	"bytes"
	"text/template"
)

type Template struct {
	Templates *template.Template
	ComposeTranslate[string, any]
}

func NewTemplate(
	Templates *template.Template,
) *Template {

	result := &Template{
		Templates: Templates,
	}

	result.ComposeTranslate = ComposeTranslate[string, any]{
		ComposeTranslatableT: result,
	}

	return result
}

func (t *Template) TranslateT(key string, arguments any) (string, error) {

	buffer := &bytes.Buffer{}

	err := t.Templates.ExecuteTemplate(buffer, key, arguments)
	return buffer.String(), err
}
