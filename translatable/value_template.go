package translatable

import (
	"reflect"
	"text/template"

	"github.com/aeralia/i18n/translatable/tpl"
	"github.com/gookit/goutil/strutil"
)

//type Value struct {
//	*Template
//}

func NewValueTemplateEn(types func(value any) (string, error)) (TranslatableT[any, any], error) {

	return NewValueTemplate(tpl.TemplateNameValueEn, types)
}

func NewValueTemplate(
	file tpl.TemplateName,
	types func(value any) (string, error),
) (TranslatableT[any, any], error) {

	tmpl := template.New("value")
	trans := NewTemplate(tmpl)

	//result := &Value{
	//	Template: trans,
	//}

	result := NewReflectValue(trans)

	tmpl.Funcs(template.FuncMap{
		"value": func(value any) (string, error) {
			return result.Translate(value, nil)
		},
		"type": types,
		"stringTruncate": func(str string) string {
			return strutil.Truncate(str, 10, "...")
		},
		"itemsMax": func() (size int) {
			return 5 - 1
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
		"add": func(a, b int) int {
			return a + b
		},
	})
	//t, err := result.Translate(1, nil)
	//_ = t
	_, err := tmpl.ParseFS(tpl.Template, string(file))

	return result, err
}

//func (t *Value) TranslateValue(value any) (string, error) {
//
//	return t.TranslateReflection(reflect.ValueOf(value))
//}
//
//func (t *Value) TranslateReflection(ref reflect.Value) (string, error) {
//
//	key := "invalid"
//	if ref.IsValid() {
//		key = ref.Kind().String()
//	}
//
//	return t.Translate(key, ref)
//}
