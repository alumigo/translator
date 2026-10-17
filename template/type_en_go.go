package template

import (
	"strings"
	"text/template"

	template2 "github.com/alumigo/template"
)

func NewTypeEnGo(
	tmpl template2.Template,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("typeEnGo"))

	}

	tmpl.Funcs(template.FuncMap{
		"join": strings.Join,
		"type": func(v any) (string, error) {
			return NewTypeRender(tmpl, v)
		},
	})

	return tmpl.Parse(TypeEnGo)
}
