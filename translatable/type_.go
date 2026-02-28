package translatable

//
//import (
//	"reflect"
//	"text/template"
//
//	"github.com/aeralia/function/function"
//	"github.com/aeralia/i18n/translatable/tpl"
//)
//
//////go:embed type_en.go
////var typeEn embed.FS
//
////
////func NewTypeEn() {
////	t, err := template.ParseFS(typeEn)
////	t.ExecuteTemplate()
////
////}
//
//func NewTypeEn() *Type {
//
//	return function.CallOrPanicArg1(NewType, "type_en.tpl")
//}
//
//func NewTypeGoEn() *Type {
//
//	return function.CallOrPanicArg1(NewType, "type_en_go.tpl")
//}
//
//type Type struct {
//	*Template
//}
//
//func NewType(file tpl.TemplateType) (*Type, error) {
//
//	tmpl := template.New("type")
//	trans := NewTemplate(tmpl)
//	result := &Type{
//		Template: trans,
//	}
//
//	tmpl.Funcs(template.FuncMap{
//		"type": result.TranslateReflection,
//	})
//
//	_, err := tmpl.ParseFS(tpl.Template, string(file))
//
//	return result, err
//}
//
//func (t *Type) TranslateValue(value any) (string, error) {
//
//	return t.TranslateReflection(reflect.TypeOf(value))
//}
//
//func (t *Type) TranslateReflection(ref reflect.Type) (string, error) {
//
//	key := "invalid"
//	if ref != nil {
//		key = ref.ComposeTypeKind().String()
//	}
//
//	return t.Translate(key, ref)
//}
//
////func reflectType(file string) (*translatable.Template, error) {
////
////	tmpl := template.New("type")
////	trans := translatable.NewTemplate(tmpl)
////
////	tmpl.Funcs(template.FuncMap{
////		"type": trans.Translate,
////	})
////
////	_, err := tmpl.ParseFS(Fs, file)
////
////	return trans, err
////}
