package translator

import (
	"golang.org/x/text/language"
)

type ComposeFromAny[From any, To any] struct {
	TranslatorFromTo interface {
		TranslateFromTo(From, language.Tag) (To, bool, error)
	}
}

func (this ComposeFromAny[From, To]) Translate(
	from any,
	lang language.Tag,
) (any, bool, error) {

	return TranslateForFrom[From, To](this.TranslatorFromTo, from, lang)

}
