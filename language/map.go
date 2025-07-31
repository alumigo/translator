package i18n_language

import (
	"github.com/samber/lo"
	"golang.org/x/text/language"
)

type Map[Data any] struct {
	languages      map[language.Tag]Data
	defaultValue   Data
	matcherOptions []language.MatchOption
	matcher        language.Matcher
}

func NewMap[Data any](
	lang map[language.Tag]Data,
	defaultValue Data,
	options []language.MatchOption,
) *Map[Data] {

	result := &Map[Data]{
		defaultValue:   defaultValue,
		matcherOptions: options,
		languages:      lang,
	}

	result.RefreshMatcher()

	return result
}

func (receiver *Map[Data]) Set(tag language.Tag, data Data) {

	receiver.languages[tag] = data
	receiver.RefreshMatcher()
}

func (receiver *Map[Data]) Delete(tag language.Tag) {

	delete(receiver.languages, tag)
	receiver.RefreshMatcher()
}

func (receiver *Map[Data]) Length() int {

	return len(receiver.languages)
}

func (receiver *Map[Data]) RefreshMatcher() {

	keys := lo.Keys(receiver.languages)
	receiver.matcher = language.NewMatcher(keys, receiver.matcherOptions...)
}

func (receiver *Map[Data]) Default() Data {

	return receiver.defaultValue
}

func (receiver *Map[Data]) Get(tag language.Tag) Data {

	match, _, confidence := receiver.matcher.Match(tag)

	result, ok := receiver.languages[match]
	if !ok {
		return receiver.defaultValue
	}

	if confidence == language.No || match == language.Und {
		return receiver.defaultValue
	}

	return result
}
