package translatable

import (
	"reflect"
)

type ReflectValueArgument struct {
	Type     reflect.Type
	Argument any
	Value    any
}

type ReflectValue struct {
	Translatable TranslatableT[string, any]
}

func NewReflectValue(
	templates TranslatableT[string, any],
) *ReflectValue {

	return &ReflectValue{
		Translatable: templates,
	}
}

func (t *ReflectValue) TranslateT(value any, arguments any) (string, error) {

	arg := ReflectValueArgument{
		Type:     reflect.TypeOf(value),
		Argument: arguments,
		Value:    value,
	}

	key := "invalid"
	if arg.Type != nil {
		key = arg.Type.Kind().String()
		//arg.Value = value.Interface()
	}

	return t.Translatable.Translate(key, arg)

}
func (t *ReflectValue) Translate(ref any, arguments any) (string, error) {

	//rv, ok := ref.(reflect.Value)
	//if !ok {
	//	rv = reflect.ValueOf(ref)
	//}
	return t.TranslateT(ref, arguments)
}
