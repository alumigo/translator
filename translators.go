package translator

import (
	"golang.org/x/text/language"
)

type Translators []Translator

func (this Translators) Translate(value any, lang language.Tag) (any, bool, error) {

	for _, h := range this {

		result, ok, err := h.Translate(value, lang)
		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}
