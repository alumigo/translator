package template

import (
	"bytes"
	"reflect"
	"text/template"

	template2 "github.com/alumigo/strings/template"
	"github.com/gookit/goutil/strutil"
)

func NewValueEn(
	tmpl template2.Template,
	typeCallback func(any) (string, error),
	stringMaxLength int,
	itemMaxLength int,
) (template2.Template, error) {

	if tmpl == nil {
		tmpl = template2.NewText(template.New("valueEn"))
	}

	tmpl.Funcs(template.FuncMap{
		"stringTruncate": func(str string) string {
			return strutil.Truncate(str, stringMaxLength, "...")
		},
		"itemsMax": func() (size int) {
			return itemMaxLength
		},
		"add": func(a, b int) int {
			return a + b
		},
		"type": typeCallback,
		"value": func(v any) (string, error) {
			return NewValueEnRender(tmpl, v)
		},
		"dereference": func(v any) any {

			reflectValue := reflect.ValueOf(v)

			if !reflectValue.IsValid() {
				return "<null>"
			}

			if reflectValue.IsNil() {
				return reflect.Zero(reflectValue.Type().Elem()).Interface()
			}

			return reflectValue.Elem().Interface()
		},
	})

	return tmpl.Parse(ValueEn)
}

func NewValueEnDefault(
	tmpl template2.Template,
	typeCallback func(any) (string, error),
) (template2.Template, error) {

	return NewValueEn(tmpl, typeCallback, 10, 4)
}

func NewValueEnRender(tmpl template2.Template, value any) (string, error) {

	rt, ok := value.(reflect.Type)
	if !ok {
		rt = reflect.TypeOf(value)
	}

	key := "invalid"
	if rt != nil {
		key = rt.Kind().String()
	}

	buffer := &bytes.Buffer{}

	err := tmpl.ExecuteTemplate(buffer, key, value)
	return buffer.String(), err
}
