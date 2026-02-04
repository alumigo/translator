package translatable

import (
	"reflect"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/value/container"
)

//type ReflectValueArgument struct {
//	Type     reflect.Type
//	Argument any
//	Value    any
//}

type Value struct {
	Translatable container.MapContainerT[string, TranslatableT[any]]
}

func NewReflectValue(
	templates container.MapContainerT[string, TranslatableT[any]],
) *Value {

	return &Value{
		Translatable: templates,
	}
}

func (this *Value) TranslateT(value any) (string, error) {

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

	return t.Translate(value)

}
func (this *Value) Translate(value any) (string, error) {

	return this.TranslateT(value)
}
