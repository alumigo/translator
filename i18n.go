package i18n

import (
	"golang.org/x/text/language"
)

type TranslateT[From any, To any] interface {
	ComposeTranslateT[From, To]
	Translate
}

type Translate interface {
	Translate(any, language.Tag) (any, bool, error)
}

type ComposeTranslateT[From any, To any] interface {
	TranslateT(From, language.Tag) (To, bool, error)
}
