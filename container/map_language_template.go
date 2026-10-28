package container

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	template2 "github.com/alumigo/template"
	conversion2 "github.com/alumigo/translator/conversion"
	"github.com/samber/lo"
	"golang.org/x/text/language"
)

type MapLanguageTemplate[Value any] struct {
	container.ComposeSetToTyped[map[language.Tag]Value]
	container.ComposeGetFromTyped[map[language.Tag]Value]

	conversion.ComposeIterableSelf[conversion.Conversion[[]language.Tag, Value]]
	conversion.ComposeTargetType[Value]
	conversion.ComposeAcceptType[[]language.Tag]
	conversion.ComposeConvertToType[[]language.Tag, Value]

	container      map[language.Tag]Value
	matcherOptions []language.MatchOption
	matcher        language.Matcher
	defaultValue   *container.StdValue[Value]

	keys []language.Tag
}

func NewMapLanguage[Value any](
	languages map[language.Tag]Value,
	options []language.MatchOption,
) *MapLanguageTemplate[Value] {

	result := &MapLanguageTemplate[Value]{
		defaultValue: container.NewValueEmpty[Value](),
	}
	result.ComposeSetToTyped.Set = result
	result.ComposeGetFromTyped.Get = result
	result.ComposeConvertToType.Conversion = result

	_ = result.Set(languages)
	result.SetMatcherOptions(options)

	return result
}

func NewMapLanguageWithDefault[Value any](
	languages map[language.Tag]Value,
	defaultValue Value,
	options []language.MatchOption,
) *MapLanguageTemplate[Value] {

	maps := NewMapLanguage[Value](languages, options)

	_ = maps.Default().Set(defaultValue)

	return maps
}
func NewMapLanguageWithDefaultLanguage[Value any](
	languages map[language.Tag]Value,
	defaultValue language.Tag,
	options []language.MatchOption,
) *MapLanguageTemplate[Value] {

	maps := NewMapLanguage[Value](languages, options)

	def, ok := languages[defaultValue]
	if ok {
		_ = maps.Default().Set(def)
	}

	return maps
}

func NewMapLanguageWrapConversion[KeyParameter any](
	source *MapLanguageTemplate[template2.Template],
) *MapLanguageTemplate[conversion.Conversion[KeyParameter, any]] {

	resultMap := make(map[language.Tag]conversion.Conversion[KeyParameter, any], len(source.container))

	for key, value := range source.container {

		executor := conversion2.NewTemplate[KeyParameter](value)
		conv := conversion.NewWrapAnyResult[KeyParameter, string](executor)
		resultMap[key] = conv
	}

	result := NewMapLanguage[conversion.Conversion[KeyParameter, any]](
		resultMap,
		source.GetMatcherOptions(),
	)

	def := source.Default()
	if def.IsSet() {

		executor := conversion2.NewTemplate[KeyParameter](def.Get())
		conv := conversion.NewWrapAnyResult[KeyParameter, string](executor)
		_ = result.Default().Set(conv)
	}

	return result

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

func (this *MapLanguageTemplate[Data]) Convert(tags []language.Tag) (Data, bool, error) {

	// direct access
	for _, tag := range tags {
		value, ok := this.container[tag]
		if ok {
			return value, ok, nil
		}
	}

	// matcher access
	match, _, confidence := this.matcher.Match(tags...)

	if confidence == language.No || match == language.Und {

		if this.defaultValue.IsSet() {

			return this.defaultValue.Get(), true, nil
		}
		var zero Data
		return zero, false, nil
	}

	value, ok := this.container[match]
	return value, ok, nil
}

func (this *MapLanguageTemplate[Data]) Set(values map[language.Tag]Data) error {

	if values == nil {
		values = map[language.Tag]Data{}
	}

	this.container = values
	this.RefreshMatcher()
	return nil
}

func (this *MapLanguageTemplate[Data]) Get() map[language.Tag]Data {

	return this.container

}

func (this *MapLanguageTemplate[Data]) Languages() []language.Tag {

	return this.keys
}

func (this *MapLanguageTemplate[Data]) RefreshMatcher() {

	this.keys = lo.Keys(this.container)
	this.matcher = language.NewMatcher(this.keys, this.matcherOptions...)
}
