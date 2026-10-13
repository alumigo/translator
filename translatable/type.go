package translatable

//
//import (
//	"reflect"
//
//	"github.com/alumigo/container"
//	"github.com/alumigo/errors"
//)
//
//type ReflectTypeArgument struct {
//	Type  reflect.Type
//	Value any
//}
//
//type Type struct {
//	Translatable container.MapContainerT[string, TranslatableT[any]]
//}
//
//func NewType(
//	templates container.MapContainerT[string, TranslatableT[any]],
//) *Type {
//
//	return &Type{
//		Translatable: templates,
//	}
//}
//
//func (this *Type) TranslateT(value any) (string, error) {
//
//	rt, ok := value.(reflect.Type)
//	if !ok {
//		rt = reflect.TypeOf(value)
//	}
//
//	key := "invalid"
//	if rt != nil {
//		key = rt.Kind().String()
//	}
//
//	t, ok2, err := this.Translatable.GetItemT(key)
//	if !ok2 {
//		return "", errors.NewNotFound(key)
//	}
//	if err != nil {
//		return "", err
//	}
//
//	return t.TranslateT(ReflectTypeArgument{
//		Type:  rt,
//		Value: value,
//	})
//
//}
//
//func (this *Type) Translate(value any) (string, error) {
//
//	//rt, ok := ref.(reflect.Type)
//	//if !ok {
//	//	rt = reflect.TypeOf(ref)
//	//}
//	return this.TranslateT(value)
//}
