package translatable

//
//import (
//	"github.com/alumigo/errors"
//	"github.com/alumigo/types"
//)
//
//type ComposeTranslate[Arg any] struct {
//	ComposeTranslatableT[Arg]
//}
//
//func (t *ComposeTranslate[Arg]) Translate(arguments any) (string, error) {
//
//	assertedValue, ok := types.IsCompatible[Arg](arguments)
//	if !ok {
//		return "", errors.NewTypeFromValue(assertedValue, arguments, nil)
//	}
//
//	return t.TranslateT(assertedValue)
//}
