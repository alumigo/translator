package language_mapped

//
//import (
//	"github.com/aeralia/i18n/translatable"
//	"github.com/aeralia/value/container"
//	"golang.org/x/text/language"
//)
//
//// TODO REMOVE
//var _ = func() container.MapGetT[string, translatable.Translatable] {
//
//	return &LanguageMapped[translatable.Translatable]{}
//}()
//
//type LanguageMapped[Data any] struct {
//	languages map[language.Tag]Data
//	defaults  Data
//	//languages []language.Tag
//	//isDirty bool
//	matcher language.Matcher
//}
//
//func NewLanguageMapped[Data any](
//	maps map[language.Tag]Data,
//	defaults Data,
//) *LanguageMapped[Data] {
//
//	//func(m value.SetterT[Data]) {}(&LanguageMapped[Data])
//
//	return &LanguageMapped[Data]{
//		languages: maps,
//		defaults:  defaults,
//	}
//}
//
////func (this *LanguageMapped[Data]) Valid() bool {
////
////	return len(this.languages) > 0
////}
////
////func (this *LanguageMapped[Data]) IsEmpty() bool {
////
////	return len(this.languages) == 0
////}
//
//func (this *LanguageMapped[Data]) Translate(lang language.Tag) Data {
//
//	if this.matcher == nil {
//		this.matcher = this.newMatcher()
//	}
//
//	match, _, confidence := this.matcher.Match(lang)
//
//	result, ok := this.languages[match]
//	if !ok {
//		return this.defaults
//	}
//
//	if confidence == language.No || match == language.Und {
//		return this.defaults
//	}
//
//	return result
//}
//
//func (this *LanguageMapped[Data]) newMatcher() language.Matcher {
//
//	languages := make([]language.Tag, len(this.languages))
//
//	for lang := range this.languages {
//
//		languages = append(languages, lang)
//	}
//
//	return language.NewMatcher(languages)
//}
//
//func (this *LanguageMapped[Data]) SetTranslate(lang language.Tag, data Data) {
//
//	this.languages[lang] = data
//	this.matcher = nil
//}
