package translatable

import (
	"text/template"

	"github.com/aeralia/i18n/translatable/tpl"
)

////go:embed type_en.go
//var typeEn embed.FS

//
//func NewTypeEn() {
//	t, err := template.ParseFS(typeEn)
//	t.ExecuteTemplate()
//
//}

func NewTypeTemplateEn() (TranslatableT[any], error) {

	return NewTypeTemplate(tpl.TemplateTypeEn)
}

func NewTypeTemplateGoEn() (TranslatableT[any], error) {

	return NewTypeTemplate(tpl.TemplateTypeEnGo)
}

//type Type struct {
//	*Template
//}

func NewTypeTemplate(file tpl.TemplateType) (TranslatableT[any], error) {

	tmpl := template.New("type")
	//trans := NewTemplateBlock[string, any, TranslatableT[any]](tmpl, func(t *template.Template) (TranslatableT[any], error) {
	//	return NewTemplate[any](t), nil
	//})
	trans := NewTemplateBlock[any, TranslatableT[any]](tmpl, func(t *template.Template) (TranslatableT[any], error) {
		return NewTemplate[any](t), nil
	})

	result := NewType(trans)

	tmpl.Funcs(template.FuncMap{
		"type": result.Translate,
	})

	_, err := tmpl.ParseFS(tpl.Template, string(file))

	return result, err

	//return result, err
}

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

//func reflectType(file string) (*translatable.Template, error) {
//
//	tmpl := template.New("type")
//	trans := translatable.NewTemplate(tmpl)
//
//	tmpl.Funcs(template.FuncMap{
//		"type": trans.Translate,
//	})
//
//	_, err := tmpl.ParseFS(Fs, file)
//
//	return trans, err
//}
