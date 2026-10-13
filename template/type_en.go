package template

import (
	"bytes"
	"reflect"
	"strings"
	"text/template"

	template2 "github.com/alumigo/strings/template"
)

func NewTypeEn(
	tmpl template2.Template,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("typeEn"))
	}

	tmpl.Funcs(template.FuncMap{
		"join": strings.Join,
		"type": func(v any) (string, error) {
			return NewTypeRender(tmpl, v)
		},
	})

	return tmpl.Parse(TypeEn)
}

func NewTypeEnGo(
	tmpl template2.Template,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("typeEn"))

	}

	tmpl.Funcs(template.FuncMap{
		"join": strings.Join,
		"type": func(v any) (string, error) {
			return NewTypeRender(tmpl, v)
		},
	})

	return tmpl.Parse(TypeEnGo)
}

func NewTypeRender(tmpl template2.Template, value any) (string, error) {

	rt, ok := value.(reflect.Type)
	if !ok {
		rt = reflect.TypeOf(value)
	}

	key := "invalid"
	if rt != nil {
		key = rt.Kind().String()
	}

	buffer := &bytes.Buffer{}

	err := tmpl.ExecuteTemplate(buffer, key, rt)
	return buffer.String(), err
}
