package translatable

//
//import (
//	"github.com/alumigo/container"
//	"github.com/samber/lo"
//	"golang.org/x/text/language"
//)
//
//type Map[Data any] struct {
//	languages      map[language.Tag]Data
//	defaultValue   Data
//	matcherOptions []language.MatchOption
//	matcher        language.Matcher
//
//	container.ComposeGetItemFromTyped[language.Tag, Data]
//	container.ComposeSetItemToTyped[language.Tag, Data]
//}
//
//// TODO CHANGE TO CONTAINER
//func NewMap[Data any](
//	lang map[language.Tag]Data,
//	defaultValue Data,
//	options []language.MatchOption,
//) *Map[Data] {
//
//	result := &Map[Data]{
//		defaultValue:   defaultValue,
//		matcherOptions: options,
//		languages:      lang,
//	}
//
//	result.ComposeGetItemFromTyped.MapGetT = result
//	result.ComposeSetItemToTyped.MapSetT = result
//
//	result.RefreshMatcher()
//
//	return result
//}
//
//func (receiver *Map[Data]) GetT() map[language.Tag]Data {
//
//	return receiver.languages
//}
//
//func (receiver *Map[Data]) Get() any {
//
//	return receiver.languages
//}
//
//func (receiver *Map[Data]) SetItemT(tag language.Tag, data Data) error {
//
//	if receiver.languages == nil {
//		receiver.languages = make(map[language.Tag]Data)
//	}
//	receiver.languages[tag] = data
//	receiver.RefreshMatcher()
//	return nil
//}
//
//func (receiver *Map[Data]) GetItemT(tag language.Tag) (Data, bool, error) {
//
//	match, _, confidence := receiver.matcher.Match(tag)
//
//	result, ok := receiver.languages[match]
//	if !ok {
//		return receiver.defaultValue, true, nil
//	}
//
//	if confidence == language.No || match == language.Und {
//		return receiver.defaultValue, true, nil
//	}
//
//	return result, true, nil
//}
//
//func (receiver *Map[Data]) Delete(tag language.Tag) {
//
//	delete(receiver.languages, tag)
//	receiver.RefreshMatcher()
//}
//
//func (receiver *Map[Data]) Length() int {
//
//	return len(receiver.languages)
//}
//
//func (receiver *Map[Data]) RefreshMatcher() {
//
//	keys := lo.Keys(receiver.languages)
//	receiver.matcher = language.NewMatcher(keys, receiver.matcherOptions...)
//}
//
//func (receiver *Map[Data]) Default() Data {
//
//	return receiver.defaultValue
//}
//
//func (receiver *Map[Data]) IterateT(yield func(language.Tag, Data) bool) {
//
//	for tag, data := range receiver.languages {
//		if !yield(tag, data) {
//			break
//		}
//	}
//}
