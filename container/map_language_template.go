package container

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	conversion2 "github.com/alumigo/i18n/conversion"
	template2 "github.com/alumigo/strings/template"
	"github.com/samber/lo"
	"golang.org/x/text/language"
)

type containerMap[Value any] = container.Map[language.Tag, Value]

type MapLanguageTemplate[Value any] struct {
	*containerMap[Value]
	matcherOptions []language.MatchOption
	matcher        language.Matcher
	defaultValue   *container.StdValue[Value]
	container.ComposeGetItemFromTyped[language.Tag, Value]
	container.ComposeSetToTyped[map[language.Tag]Value]
}

//func MapOptionDefault[Value any](v Value) func(*Map[Value]) {
//
//	return func(m *Map[Value]) {
//		_ = m.Default().Set(v)
//	}
//}
//
//func MapOptionMatcher[Value any](options []language.MatchOption) func(*Map[Value]) {
//
//	return func(m *Map[Value]) {
//		m.SetMatcherOptions(options)
//	}
//}

func NewMapLanguage[Value any](
	languages map[language.Tag]Value,
	//defaultValue *Value,
	options []language.MatchOption,
	// options ...func(*Map[Value]),
) *MapLanguageTemplate[Value] {

	result := &MapLanguageTemplate[Value]{
		defaultValue:   container.NewValueEmpty[Value](),
		matcherOptions: nil,
		containerMap:   container.NewMap[language.Tag, Value](languages),
	}
	result.ComposeSetToTyped.SetT = result
	result.ComposeGetItemFromTyped.MapGetT = result

	//if defaultValue != nil {
	//	_ = result.defaultValue.Set(*defaultValue)
	//}

	//for _, option := range options {
	//	option(result)
	//}

	result.SetMatcherOptions(options)

	result.RefreshMatcher()

	return result
}

func NewMapLanguageWithDefault[Value any](
	languages map[language.Tag]Value,
	defaultValue *Value,
	options []language.MatchOption,
) *MapLanguageTemplate[Value] {

	maps := NewMapLanguage[Value](languages, options)
	_ = maps.Default().Set(defaultValue)
	return maps
}

func NewMapLanguageFromTemplateKey[KeyParameter any](
	tmpl template2.Template,
	defaultLanguage language.Tag,
	includeParent bool,
	options []language.MatchOption,
) (*MapLanguageTemplate[conversion.Parameter[KeyParameter]], error) {

	var defaults conversion.Parameter[KeyParameter]
	maps := make(map[language.Tag]conversion.Parameter[KeyParameter])

	for _, v := range template2.Split(tmpl, includeParent) {

		subName := v.Name()

		tag, err2 := language.Parse(subName)
		if err2 != nil {
			return nil, err2
		}

		result := conversion2.NewTemplate[KeyParameter](v)
		maps[tag] = result

		if defaultLanguage != language.Und && tag == defaultLanguage {
			defaults = result
		}
	}

	mapped := NewMapLanguage(maps, options)
	if defaults != nil {
		_ = mapped.Default().Set(defaults)
	}

	return mapped, nil
}

//
//func NewMapKeyName[KeyParameter any](
//	tmpl template2.Template,
//	defaultName string,
//	options []language.MatchOption,
//) (*Map[conversion.Parameter[KeyParameter]], error) {
//
//	var defaults conversion.Parameter[KeyParameter]
//	maps := make(map[string]conversion.Parameter[KeyParameter])
//
//	for _, v := range template2.Subtemplates(tmpl) {
//
//		subName := v.Name()
//
//		result := conversion2.NewTemplate[KeyParameter](v)
//		maps[subName] = result
//
//		if subName == defaultName {
//			defaults = result
//		}
//	}
//
//	mapped := NewMap(maps, options)
//	if defaults != nil {
//		_ = mapped.Default().Set(defaults)
//	}
//
//	return mapped, nil
//}

func (this *MapLanguageTemplate[Data]) GetMatcherOptions() []language.MatchOption {

	return this.matcherOptions
}

func (this *MapLanguageTemplate[Data]) SetMatcherOptions(options []language.MatchOption) {

	this.matcherOptions = options
	this.RefreshMatcher()
}

func (this *MapLanguageTemplate[Data]) Default() *container.StdValue[Data] {

	return this.defaultValue
}

func (this *MapLanguageTemplate[Data]) GetItemT(tag language.Tag) (Data, bool, error) {

	// direct access
	value, ok, err := this.containerMap.GetItemT(tag)
	if err != nil || ok {
		return value, ok, err
	}

	// matcher access
	match, _, confidence := this.matcher.Match(tag)

	value, ok, err = this.containerMap.GetItemT(tag)
	if err != nil || ok {
		return value, ok, err
	}

	if confidence == language.No || match == language.Und {

		if this.defaultValue.IsSet() {
			return this.defaultValue.GetT(), true, nil
		}
	}

	return value, false, nil
}

func (this *MapLanguageTemplate[Data]) SetItemT(tag language.Tag, value Data) error {

	err := this.containerMap.SetItemT(tag, value)
	this.RefreshMatcher()
	return err
}

func (this *MapLanguageTemplate[Data]) SetT(tag map[language.Tag]Data) error {

	err := this.containerMap.SetT(tag)
	this.RefreshMatcher()
	return err
}

func (this *MapLanguageTemplate[Data]) DeleteItemT(tag language.Tag) error {

	err := this.containerMap.DeleteItemT(tag)
	this.RefreshMatcher()
	return err
}

func (this *MapLanguageTemplate[Data]) RefreshMatcher() {

	keys := lo.Keys(this.containerMap.GetT())
	this.matcher = language.NewMatcher(keys, this.matcherOptions...)
}
