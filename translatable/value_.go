package translatable

//
//import (
//	"reflect"
//	"text/template"
//
//	"github.com/aeralia/function/function"
//	"github.com/aeralia/i18n/translatable/tpl"
//	"github.com/gookit/goutil/strutil"
//)
//
//type Value struct {
//	*Template
//}
//
//func NewValueTemplate(
//	file string,
//	types func(value any) (string, error),
//) (*Value, error) {
//
//	tmpl := template.New("value")
//	trans := NewTemplate(tmpl)
//
//	result := &Value{
//		Template: trans,
//	}
//
//	tmpl.Funcs(template.FuncMap{
//		"value": result.TranslateValue,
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
//	_, err := tmpl.ParseFS(tpl.Template, file)
//
//	return result, err
//}
//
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
//
//func NewValueEn(types func(value any) (string, error)) *Value {
//
//	return function.CallOrPanicArg2(NewValueTemplate, "value_en.tpl", types)
//}
