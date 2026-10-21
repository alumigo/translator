package conversion

import (
	"reflect"

	template2 "github.com/alumigo/template"

	"github.com/alumigo/container"
	tpl "github.com/alumigo/translator/template"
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

	tmpl, err := tpl.NewValueEnDefault(nil, template2.CallbackFromConversion(types.Convert))
	if err != nil {
		return nil, err
	}

	result, err = NewValueTemplate(tmpl)

	return result, err
}

func (this *Value) Convert(value any) (string, bool, error) {

	rt, ok := value.(reflect.Type)
	if !ok {
		rt = reflect.TypeOf(value)
	}

	key := "invalid"
	if rt != nil {
		key = rt.Kind().String()
	}

	t, ok2, err := this.Translatable.GetItemT(key)
	if !ok2 || err != nil {
		return "", ok2, err
	}

	return t.Convert(value)

}

//func (this *Value) ConvertParam(value any) (string, error) {
//
//	return this.ConvertParamT(value)
//}
