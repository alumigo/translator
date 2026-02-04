package i18n

//
//import (
//	"bytes"
//	"golang.org/x/text/language"
//	"text/template"
//)
//
//type Template[Key ~string] struct {
//	language       language.Tag
//	Templates      map[Key]*template.Template
//	OnExecuteError func(err error)
//}
//
//func NewTemplate[Key ~string](
//	lang language.Tag,
//	Templates map[Key]*template.Template,
//	onExecuteError func(err error),
//) *Template[Key] {
//	return &Template[Key]{
//		language:       lang,
//		Templates:      Templates,
//		OnExecuteError: onExecuteError,
//	}
//}
//
//func (t Template[Key]) Translate(key Key, arguments any) string {
//
//	message, ok := t.Templates[key]
//	if !ok {
//		return string(key)
//	}
//
//	buffer := &bytes.Buffer{}
//	err := message.Execute(buffer, arguments)
//	if err != nil {
//
//		t.OnExecuteError(err)
//		return string(key)
//
//	}
//
//	return buffer.String()
//}
//
//func (t Template[Key]) SetLanguage(lang language.Tag) {
//	t.language = lang
//}
//
//func (t Template[Key]) Language() language.Tag {
//	return t.language
//}
