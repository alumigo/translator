package translator

//
//type Map[Value any] struct {
//	*container.Map[language.Tag, conversion.Conversion[Value]]
//	matcherOptions []language.MatchOption
//	matcher        language.Matcher
//	defaultValue   conversion.Conversion[Value]
//
//	container.ComposeGetItemFromTyped[language.Tag, conversion.Conversion[Value]]
//	container.ComposeSetItemToTyped[language.Tag, conversion.Conversion[Value]]
//	ComposeTranslate[Value]
//}
//
//func NewMap[Value any](
//	languages map[language.Tag]conversion.Conversion[Value],
//	defaultValue conversion.Conversion[Value],
//	options []language.MatchOption,
//) *Map[Value] {
//
//	result := &Map[Value]{
//		defaultValue:   defaultValue,
//		matcherOptions: options,
//		Map:            container.NewMap[language.Tag, conversion.Conversion[Value]](languages),
//	}
//
//	result.ComposeGetItemFromTyped.MapGetT = result
//	result.ComposeSetItemToTyped.MapSetT = result
//	result.ComposeTranslate.ComposeTranslatorT = result
//
//	result.RefreshMatcher()
//
//	return result
//
//}
//
//func (this *Map[Data]) GetItemT(tag language.Tag) (conversion.Conversion[Data], bool, error) {
//
//	// direct access
//	value, ok, err := this.Map.GetItemT(tag)
//	if err != nil || ok {
//		return value, ok, err
//	}
//
//	// matcher access
//	match, _, confidence := this.matcher.Match(tag)
//
//	value, ok, err = this.Map.GetItemT(tag)
//	if err != nil || ok {
//		return value, ok, err
//	}
//
//	if confidence == language.No || match == language.Und {
//		return this.defaultValue, true, nil
//	}
//
//	return value, false, nil
//}
//
//func (this *Map[Value]) TranslateT(lang language.Tag, value Value) (string, error) {
//
//	translator, ok, err := this.GetItemT(lang)
//	if err != nil {
//		return "", err
//	}
//	if !ok {
//		return "", errors.NewNotFound(lang)
//	}
//
//	return translator.ConvertParamT(value)
//}
//
//func (this *Map[Data]) RefreshMatcher() {
//
//	keys := lo.Keys(this.Map.GetT())
//	this.matcher = language.NewMatcher(keys, this.matcherOptions...)
//}
