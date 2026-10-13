package translatable

//
//import (
//	"github.com/alumigo/errors"
//
//	"reflect"
//
//	"github.com/alumigo/container"
//)
//
//type Value struct {
//	Translatable container.MapContainerT[string, TranslatableT[any]]
//}
//
//func NewReflectValue(
//	templates container.MapContainerT[string, TranslatableT[any]],
//) *Value {
//
//	return &Value{
//		Translatable: templates,
//	}
//}
//
//func (this *Value) TranslateT(value any) (string, error) {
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
//	return t.Translate(value)
//}
//
//func (this *Value) Translate(value any) (string, error) {
//
//	return this.TranslateT(value)
//}
