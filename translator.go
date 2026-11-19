package translator

import (
	"golang.org/x/text/language"
)

type TranslatorAny interface {
	TranslateAny(any, []language.Tag) (any, bool, error)
}

type Translator[From any, To any] interface {
	TranslatorAny
	Translate(From, []language.Tag) (To, bool, error)
}
