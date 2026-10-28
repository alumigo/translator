package translator

import (
	"golang.org/x/text/language"
)

type ComposeFromAny[From any, To any] struct {
	Translator interface {
		Translate(From, []language.Tag) (To, bool, error)
	}
}

func (this ComposeFromAny[From, To]) TranslateAny(
	from any,
	lang []language.Tag,
) (any, bool, error) {

	return TranslateForFrom[From, To](this.Translator, from, lang)

}
