package conversion

import (
	"reflect"

	"github.com/alumigo/container"
	"github.com/alumigo/errors"
	tpl "github.com/alumigo/i18n/template"
	"github.com/alumigo/strings/template"
)

type Type struct {
	Translatable container.MapGetT[string, Conversion[reflect.Type]]
}

func NewType(
	templates container.MapGetT[string, Conversion[reflect.Type]],
) *Type {

	return &Type{
		Translatable: templates,
	}
}

func NewTypeTemplate(tmpl template.Template) (*Type, error) {

	maps, err := NewTemplateBlockDefault[reflect.Type](tmpl)
	if err != nil {
		return nil, err
	}

	return NewType(maps), err
}

func NewTypeEn() (result *Type, _ error) {

	tmpl, err := tpl.NewTypeEn(nil)
	if err != nil {
		return nil, err
	}

	result, err = NewTypeTemplate(tmpl)

	return result, err
}

func NewTypeEnGo() (result *Type, _ error) {

	tmpl, err := tpl.NewTypeEnGo(nil)
	if err != nil {
		return nil, err
	}

	result, err = NewTypeTemplate(tmpl)

	return result, err
}

func (this *Type) ConvertParamT(value any) (string, error) {

	rt, ok := value.(reflect.Type)
	if !ok {
		rt = reflect.TypeOf(value)
	}

	key := "invalid"
	if rt != nil {
		key = rt.Kind().String()
	}

	t, ok2, err := this.Translatable.GetItemT(key)
	if err != nil {
		return "", err
	}
	if !ok2 {
		return "", errors.NewKey(key, errors.NewNotFound())
	}

	return t.ConvertParamT(rt)

}

func (this *Type) ConvertParam(value any) (string, error) {

	return this.ConvertParamT(value)
}
