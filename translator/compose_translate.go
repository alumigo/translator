package translator

//import (
//	"github.com/aeralia/errors/errors"
//)
//
//type ComposeTranslate[Arg any] struct {
//	ComposeTranslatorT[Arg]
//}
//
//func (t *ComposeTranslate[Arg]) Translate(value any) (string, error) {
//
//	assertedValue, ok := value.(Arg)
//	if !ok {
//		return "", errors.NewArgument("value", errors.NewTypeFromValue(assertedValue, value, nil))
//	}
//
//	return t.TranslateT(assertedValue)
//}
