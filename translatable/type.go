package translatable

import (
	"reflect"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/value/container"
)

type ReflectTypeArgument struct {
	Type  reflect.Type
	Value any
}

type Type struct {
	Translatable container.MapContainerT[string, TranslatableT[any]]
}

func NewType(
	templates container.MapContainerT[string, TranslatableT[any]],
) *Type {

	return &Type{
		Translatable: templates,
	}
}

func (this *Type) TranslateT(value any) (string, error) {

	rt, ok := value.(reflect.Type)
	if !ok {
		rt = reflect.TypeOf(value)
	}

	key := "invalid"
	if rt != nil {
		key = rt.Kind().String()
	}

	t, ok, err := this.Translatable.GetItemT(key)
	if !ok {
		return "", errors.NewNotFound(key)
	}
	if err != nil {
		return "", err
	}

	return t.TranslateT(ReflectTypeArgument{
		Type:  rt,
		Value: value,
	})

}

func (this *Type) Translate(value any) (string, error) {

	//rt, ok := ref.(reflect.Type)
	//if !ok {
	//	rt = reflect.TypeOf(ref)
	//}
	return this.TranslateT(value)
}
