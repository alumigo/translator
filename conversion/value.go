package conversion

import (
	"reflect"

	"github.com/alumigo/errors"
	template2 "github.com/alumigo/strings/template"

	"github.com/alumigo/container"
	tpl "github.com/alumigo/i18n/template"
)

type Value struct {
	Translatable container.MapGetT[string, Conversion[any]]
}

func NewValue(
	templates container.MapGetT[string, Conversion[any]],
) *Value {

	return &Value{
		Translatable: templates,
	}
}

func NewValueTemplate(tmpl template2.Template) (*Value, error) {

	maps, err := NewTemplateBlockDefault[any](tmpl)
	if err != nil {
		return nil, err
	}

	return NewValue(maps), err
}

func NewValueEn() (result *Value, _ error) {

	types, err := NewTypeEn()
	if err != nil {
		return nil, err
	}

	tmpl, err := tpl.NewValueEnDefault(nil, func(a any) (string, error) {
		str, err1 := types.ConvertParam(a)
		//if !ok {
		//	return "", errors.NewConversionFromValue(a, "")
		//}
		if err1 != nil {
			return "", err1
		}
		return str, nil

	})
	if err != nil {
		return nil, err
	}

	result, err = NewValueTemplate(tmpl)

	return result, err
}

func (this *Value) ConvertParamT(value any) (string, error) {

	rt, ok := value.(reflect.Type)
	if !ok {
		rt = reflect.TypeOf(value)
	}

	key := "invalid"
	if rt != nil {
		key = rt.Kind().String()
	}

	t, ok2, err := this.Translatable.GetItemT(key)
	if !ok2 {
		return "", errors.NewKey(key, errors.NewNotFound())
		//return "", false, err
	}
	if err != nil {
		return "", err
	}

	return t.ConvertParamT(value)

}

func (this *Value) ConvertParam(value any) (string, error) {

	return this.ConvertParamT(value)
}
