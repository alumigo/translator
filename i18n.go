package translator

import (
	"golang.org/x/text/language"
)

type TranslatorT[From any, To any] interface {
	ComposeTranslatorT[From, To]
	Translator
}

type Translator interface {
	Translate(any, language.Tag) (any, bool, error)
}

type ComposeTranslatorT[From any, To any] interface {
	TranslateT(From, language.Tag) (To, bool, error)
}
