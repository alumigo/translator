package translatable

//
//import (
//	"reflect"
//	"text/template"
//
//	template2 "github.com/alumigo/i18n/template"
//	"github.com/gookit/goutil/strutil"
//)
//
//func NewValueTemplateEn(types func(value any) (string, error)) (TranslatableT[any], error) {
//
//	return NewValueTemplate(template2.TemplateNameValueEn, types)
//}
//
//func NewValueTemplate(
//	file template2.TemplateName,
//	types func(value any) (string, error),
//) (TranslatableT[any], error) {
//
//	tmpl := template.New("value")
//	trans := NewTemplateBlock[any, TranslatableT[any]](tmpl, func(t *template.Template) (TranslatableT[any], error) {
//		return NewTemplate[any](t), nil
//	})
//
//	result := NewReflectValue(trans)
//
//	tmpl.Funcs(template.FuncMap{
//		"value": result.Translate,
//		"type":  types,
//		"stringTruncate": func(str string) string {
//			return strutil.Truncate(str, 10, "...")
//		},
//		"itemsMax": func() (size int) {
//			return 5 - 1
//		},
//		"dereference": func(v any) any {
//
//			reflectValue := reflect.ValueOf(v)
//
//			if !reflectValue.IsValid() {
//				return "<null>"
//			}
//
//			if reflectValue.IsNil() {
//				return reflect.Zero(reflectValue.Type().Elem()).Interface()
//			}
//
//			return reflectValue.Elem().Interface()
//		},
//		"add": func(a, b int) int {
//			return a + b
//		},
//	})
//
//	_, err := tmpl.ParseFS(template2.Template, string(file))
//
//	return result, err
//}
