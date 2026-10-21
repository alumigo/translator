package container

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	template2 "github.com/alumigo/template"
	conversion2 "github.com/alumigo/translator/conversion"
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

func NewMapLanguage[Value any](
	languages map[language.Tag]Value,
	options []language.MatchOption,
) *MapLanguageTemplate[Value] {

	result := &MapLanguageTemplate[Value]{
		defaultValue:   container.NewValueEmpty[Value](),
		matcherOptions: nil,
		containerMap:   container.NewMap[language.Tag, Value](languages),
	}
	result.ComposeSetToTyped.SetT = result
	result.ComposeGetItemFromTyped.MapGetT = result

	result.SetMatcherOptions(options)

	result.RefreshMatcher()

	return result
}

func NewMapLanguageWithDefault[Value any](
	languages map[language.Tag]Value,
	defaultValue Value,
	options []language.MatchOption,
) *MapLanguageTemplate[Value] {

	maps := NewMapLanguage[Value](languages, options)
	_ = maps.Default().SetT(defaultValue)
	return maps
}

func NewMapLanguageFromTemplateKey[KeyParameter any](
	tmpl template2.Template,
	defaultLanguage language.Tag,
	includeParent bool,
	options []language.MatchOption,
) (*MapLanguageTemplate[conversion.Conversion[KeyParameter, any]], error) {

	var defaults conversion.Conversion[KeyParameter, any]
	maps := make(map[language.Tag]conversion.Conversion[KeyParameter, any])

	for _, v := range template2.Split(tmpl, includeParent) {

		subName := v.Name()

		tag, err2 := language.Parse(subName)
		if err2 != nil {
			return nil, err2
		}

		result := conversion2.NewTemplate[KeyParameter](v)
		maps[tag] = conversion.NewWrapAnyResult[KeyParameter, string](result)

		if defaultLanguage != language.Und && tag == defaultLanguage {
			defaults = conversion.NewWrapAnyResult[KeyParameter, string](result)
		}
	}

	mapped := NewMapLanguage(maps, options)
	if defaults != nil {
		_ = mapped.Default().Set(defaults)
	}

	return mapped, nil
}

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
