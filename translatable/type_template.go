package translatable

import (
	"reflect"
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

func NewTypeTemplateEn() (TranslatableT[reflect.Type, any], error) {

	return NewTypeTemplate(tpl.TemplateTypeEn)
}

func NewTypeTemplateGoEn() (TranslatableT[reflect.Type, any], error) {

	return NewTypeTemplate(tpl.TemplateTypeEnGo)
}

//type Type struct {
//	*Template
//}

func NewTypeTemplate(file tpl.TemplateType) (TranslatableT[reflect.Type, any], error) {

	tmpl := template.New("type")
	trans := NewTemplate(tmpl)
	//result := &Type{
	//	Template: trans,
	//}

	result := NewReflectType(trans)

	tmpl.Funcs(template.FuncMap{
		"type": func(ref any) (string, error) {
			return result.Translate(ref, nil)
		},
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
//		key = ref.Kind().String()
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
