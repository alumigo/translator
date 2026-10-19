package translator

import "golang.org/x/text/language"

func TranslateForFrom[From any](
	translator interface {
		TranslateFrom(From, language.Tag) (any, bool, error)
	},
	err any,
	lang language.Tag,
) (any, bool, error) {

	asserted, ok := err.(From)
	if ok {
		return translator.TranslateFrom(asserted, lang)
	}

	return nil, false, nil
}
