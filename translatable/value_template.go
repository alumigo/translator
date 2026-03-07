package translatable

import (
	"reflect"
	"text/template"

	template2 "github.com/aeralia/i18n/template"
	"github.com/gookit/goutil/strutil"
)

//type Value struct {
//	*Template
//}

func NewValueTemplateEn(types func(value any) (string, error)) (TranslatableT[any], error) {

	return NewValueTemplate(template2.TemplateNameValueEn, types)
}

func NewValueTemplate(
	file template2.TemplateName,
	types func(value any) (string, error),
) (TranslatableT[any], error) {

	tmpl := template.New("value")
	trans := NewTemplateBlock[any, TranslatableT[any]](tmpl, func(t *template.Template) (TranslatableT[any], error) {
		return NewTemplate[any](t), nil
	})

	//result := &Value{
	//	Template: trans,
	//}

	result := NewReflectValue(trans)

	tmpl.Funcs(template.FuncMap{
		"value": result.Translate,
		"type":  types,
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
	_, err := tmpl.ParseFS(template2.Template, string(file))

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
//		key = ref.ComposeTypeKind().String()
//	}
//
//	return t.Translate(key, ref)
//}
