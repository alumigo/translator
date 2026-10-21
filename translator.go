package translator

import (
	"golang.org/x/text/language"
)

type Translator interface {
	Translate(any, language.Tag) (any, bool, error)
}

//type TranslatorFrom[From any] interface {
//	TranslateFrom(From, language.Tag) (any, bool, error)
//}

type TranslatorFromTo[From any, To any] interface {
	TranslateFromTo(From, language.Tag) (To, bool, error)
}
