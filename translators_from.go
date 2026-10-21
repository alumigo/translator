package translator

//import (
//	"golang.org/x/text/language"
//)
//
//type TranslatorsFrom[Arg any] []TranslatorFrom[Arg]
//
//func (this TranslatorsFrom[Arg]) Translate(value any, lang language.Tag) (any, bool, error) {
//
//	return TranslateForFrom[Arg](this, value, lang)
//
//}
//
//func (this TranslatorsFrom[Arg]) TranslateFrom(value Arg, lang language.Tag) (result any, ok bool, err error) {
//
//	for i := range this {
//
//		result, ok, err = this[i].TranslateFrom(value, lang)
//		if ok || err != nil {
//			return result, ok, err
//		}
//	}
//
//	return result, false, nil
//}
