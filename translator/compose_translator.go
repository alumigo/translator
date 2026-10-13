package translator

//import (
//	"github.com/alumigo/errors"
//	"github.com/alumigo/types"
//	"golang.org/x/text/language"
//)
//
//type ComposeTranslate[Arg any] struct {
//	ComposeTranslatorT[Arg]
//}
//
//func (t *ComposeTranslate[Arg]) Translate(lang language.Tag, arguments any) (string, error) {
//
//	assertedValue, ok := types.IsCompatible[Arg](arguments)
//	if !ok {
//		return "", errors.NewTypeFromValue(assertedValue, arguments, nil)
//	}
//
//	return t.TranslateT(lang, assertedValue)
//}
