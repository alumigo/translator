package translator

import (
	"golang.org/x/text/language"
)

type Translators[From any, To any] []Translator[From, To]

func (this Translators[From, To]) TranslateAny(value any, lang []language.Tag) (any, bool, error) {

	return TranslateForFrom[From, To](this, value, lang)

}

func (this Translators[From, To]) Translate(value From, lang []language.Tag) (result To, ok bool, err error) {

	for i := range this {

		result, ok, err = this[i].Translate(value, lang)
		if ok || err != nil {
			return result, ok, err
		}
	}

	return result, false, nil
}
