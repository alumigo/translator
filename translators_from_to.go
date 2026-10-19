package translator

import (
	"golang.org/x/text/language"
)

type TranslatorsFromTo[Param any, From any, To any] []TranslatorFromTo[From, To]

func (this TranslatorsFromTo[Param, From, To]) Translate(value any, lang language.Tag) (any, bool, error) {

	return TranslateForFrom[Param](this, value, lang)

}

func (this TranslatorsFromTo[Param, From, To]) TranslateFrom(value Param, lang language.Tag) (result any, ok bool, err error) {

	return TranslateForFromTo[Param, From, To](this, value, lang)
}

func (this TranslatorsFromTo[Param, From, To]) TranslateFromTo(value From, lang language.Tag) (result To, ok bool, err error) {

	for i := range this {

		result, ok, err = this[i].TranslateFromTo(value, lang)
		if ok || err != nil {
			return result, ok, err
		}
	}

	return result, false, nil
}
