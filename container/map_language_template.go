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
	//container.ComposeGetItemFromTyped[language.Tag, Value]
	//container.ComposeSetItemToTyped[language.Tag, Value]
	//container.ComposeIterateKeyValueFromTyped[language.Tag, Value]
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
	//result.ComposeSetItemToTyped.MapSet = result
	result.ComposeSetToTyped.Set = result
	result.ComposeGetFromTyped.Get = result
	result.ComposeConvertToType.Conversion = result
	//result.ComposeGetItemFromTyped.MapGet = result
	//result.ComposeIterateKeyValueFromTyped.IterateKeyValue = result

	_ = result.Set(languages)
	result.SetMatcherOptions(options)
	//result.RefreshMatcher()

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

//func NewMapLanguageFromTemplateKey[KeyParameter any](
//	tmpl template2.Template,
//	defaultLanguage language.Tag,
//	includeParent bool,
//	options []language.MatchOption,
//) (*MapLanguageTemplate[conversion.Conversion[KeyParameter, any]], error) {
//
//	var defaults conversion.Conversion[KeyParameter, any]
//	maps := make(map[language.Tag]conversion.Conversion[KeyParameter, any])
//
//	for _, v := range template2.Split(tmpl, includeParent) {
//
//		subName := v.Name()
//
//		tag, err2 := language.Parse(subName)
//		if err2 != nil {
//			return nil, err2
//		}
//
//		result := conversion2.NewTemplate[KeyParameter](v)
//		maps[tag] = conversion.NewWrapAnyResult[KeyParameter, string](result)
//
//		if defaultLanguage != language.Und && tag == defaultLanguage {
//			defaults = conversion.NewWrapAnyResult[KeyParameter, string](result)
//		}
//	}
//
//	mapped := NewMapLanguage(maps, options)
//	if defaults != nil {
//		_ = mapped.Default().SetAny(defaults)
//	}
//
//	return mapped, nil
//}

func NewMapLanguageWrapConversion[KeyParameter any](
	source *MapLanguageTemplate[template2.Template],
) *MapLanguageTemplate[conversion.Conversion[KeyParameter, any]] {

	resultMap := make(map[language.Tag]conversion.Conversion[KeyParameter, any], len(source.container))

	for key, value := range source.container {

		executor := conversion2.NewTemplate[KeyParameter](value)
		conv := conversion.NewWrapAnyResult[KeyParameter, string](executor)
		//_ = result.SetItem(key, conv)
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

//func (this *MapLanguageTemplate[Data]) SetItemAny(key any, data any) error {
//
//	assertedData, ok := data.(Data)
//	if !ok {
//		return errors.NewTypeFromValue(assertedData, data)
//	}
//
//	var assertedKey []language.Tag
//	switch asserted := key.(type) {
//	case language.Tag:
//		assertedKey = []language.Tag{asserted}
//	case []language.Tag:
//		assertedKey = asserted
//	default:
//		return errors.NewTypeFromValue(assertedKey, key)
//	}
//
//	return this.SetItem(assertedKey, assertedData)
//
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

//func (this *MapLanguageTemplate[Data]) GetItemAny(key any) (any, bool, error) {
//
//	var assertedKey []language.Tag
//	switch asserted := key.(type) {
//	case language.Tag:
//		assertedKey = []language.Tag{asserted}
//	case []language.Tag:
//		assertedKey = asserted
//	default:
//		return nil, false, errors.NewTypeFromValue(assertedKey, key)
//	}
//
//	return this.GetItem(assertedKey)
//
//}

//func (this *MapLanguageTemplate[Data]) GetItem(tags language.Tag) (Data, bool, error) {
//
//	return this.Convert([]language.Tag{tags})
//}

//func (n *MapLanguageTemplate[Data]) Accept(value any) (ok bool) {
//
//	switch value.(type) {
//	case language.Tag:
//		return true
//	case []language.Tag:
//		return true
//	default:
//		return false
//	}
//}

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

	//value, ok, err := this.container.GetItem(match)
	//if ok || err != nil {
	//	return value, ok, err
	//}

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

// func (this *MapLanguageTemplate[Data]) SetItem(tag language.Tag, value Data) error {
//
//		//for _, tag := range tags {
//
//		err := this.container.SetItem(tag, value)
//		if err != nil {
//			return err
//		}
//		//}
//
//		this.RefreshMatcher()
//		return nil
//	}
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

// func (this *MapLanguageTemplate[Data]) DeleteItem(tag language.Tag) error {
//
//		err := this.container.DeleteItem(tag)
//		this.RefreshMatcher()
//		return err
//	}
func (this *MapLanguageTemplate[Data]) Languages() []language.Tag {

	return this.keys
}

func (this *MapLanguageTemplate[Data]) RefreshMatcher() {

	this.keys = lo.Keys(this.container)
	this.matcher = language.NewMatcher(this.keys, this.matcherOptions...)
}

//
//func (this *MapLanguageTemplate[Data]) Iterate(yield func(language.Tag, Data) bool) {
//
//	this.container.Iterate(yield)
//}

//func (this *MapLanguageTemplate[Data]) 	Translate(From, []language.Tag) (Data, bool, error) {
//
//	keys := lo.Keys(this.containerMap.Get())
//	this.matcher = language.NewMatcher(keys, this.matcherOptions...)
//}
