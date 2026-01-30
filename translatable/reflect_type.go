package translatable

import (
	"reflect"
)

type ReflectTypeArgument struct {
	Type     reflect.Type
	Argument any
}

type ReflectType struct {
	Translatable TranslatableT[string, any]
}

func NewReflectType(
	templates TranslatableT[string, any],
) *ReflectType {

	return &ReflectType{
		Translatable: templates,
	}
}

func (t *ReflectType) TranslateT(ref reflect.Type, arguments any) (string, error) {

	key := "invalid"
	if ref != nil {
		key = ref.Kind().String()
	}

	return t.Translatable.Translate(key, ReflectTypeArgument{
		Type:     ref,
		Argument: arguments,
	})

}

func (t *ReflectType) Translate(ref any, arguments any) (string, error) {

	rv, ok := ref.(reflect.Type)
	if !ok {
		rv = reflect.TypeOf(ref)
	}
	return t.TranslateT(rv, arguments)
}
