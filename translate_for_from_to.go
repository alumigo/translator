package translator

import "golang.org/x/text/language"

func TranslateForFromTo[Param any, From any, To any](
	translator interface {
		Translate(From, language.Tag) (To, bool, error)
	},
	from Param,
	lang language.Tag,
) (any, bool, error) {

	asserted, ok := any(from).(From)
	if ok {
		return translator.Translate(asserted, lang)
	}

	return nil, false, nil
}
