package translator

import (
	"golang.org/x/text/language"
)

type TranslatorsAny []TranslatorAny

func (this TranslatorsAny) TranslateAny(value any, lang []language.Tag) (any, bool, error) {

	for _, h := range this {

		result, ok, err := h.TranslateAny(value, lang)
		if ok || err != nil {
			return result, ok, err
		}
	}

	return nil, false, nil
}
