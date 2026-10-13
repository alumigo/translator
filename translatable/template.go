package translatable

//
//import (
//	"bytes"
//	"text/template"
//)
//
//type Template[Arg any] struct {
//	Templates *template.Template
//	ComposeTranslate[Arg]
//}
//
//func NewTemplate[Arg any](
//	Templates *template.Template,
//) *Template[Arg] {
//
//	result := &Template[Arg]{
//		Templates: Templates,
//	}
//
//	result.ComposeTranslate = ComposeTranslate[Arg]{
//		ComposeTranslatableT: result,
//	}
//
//	return result
//}
//
//func (t *Template[Arg]) TranslateT(arguments Arg) (string, error) {
//
//	buffer := &bytes.Buffer{}
//
//	err := t.Templates.Execute(buffer, arguments)
//	return buffer.String(), err
//}
