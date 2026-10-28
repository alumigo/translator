package translator

import "golang.org/x/text/language"

func TranslateForFrom[From any, To any](
	translator interface {
		Translate(From, []language.Tag) (To, bool, error)
	},
	err any,
	lang []language.Tag,
) (To, bool, error) {

	asserted, ok := err.(From)
	if ok {
		return translator.Translate(asserted, lang)
	}

	var to To
	return to, false, nil
}
