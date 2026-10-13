package translatable

//
//import (
//	"text/template"
//
//	template2 "github.com/alumigo/i18n/template"
//)
//
//func NewTypeTemplateEn() (TranslatableT[any], error) {
//
//	return NewTypeTemplate(template2.TypeEn)
//}
//
//func NewTypeTemplateGoEn() (TranslatableT[any], error) {
//
//	return NewTypeTemplate(template2.TemplateTypeEnGo)
//}
//
//func NewTypeTemplate(file template2.TemplateType) (TranslatableT[any], error) {
//
//	tmpl := template.New("type")
//
//	trans := NewTemplateBlock[any, TranslatableT[any]](tmpl, func(t *template.Template) (TranslatableT[any], error) {
//		return NewTemplate[any](t), nil
//	})
//
//	result := NewType(trans)
//
//	tmpl.Funcs(template.FuncMap{
//		"type": result.Translate,
//	})
//
//	_, err := tmpl.ParseFS(template2.Template, string(file))
//
//	return result, err
//
//}
