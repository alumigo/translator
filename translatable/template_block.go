package translatable

//
//import (
//	"fmt"
//	"text/template"
//
//	"github.com/alumigo/errors"
//
//	"github.com/alumigo/container"
//	"github.com/samber/lo"
//)
//
//// TODO REMOVE
//var _ = func() container.MapGetT[string, TranslatableT[any]] {
//
//	return &TemplateBlock[any, TranslatableT[any]]{}
//}()
//
//// TODO REMOVE
//var _ = func() TranslatableT[lo.Entry[string, int]] {
//
//	return &TemplateBlock[int, TranslatableT[int]]{}
//}()
//
//// TemplateBlock handle single template with multiple block.
//type TemplateBlock[Arg any, Trans TranslatableT[Arg]] struct {
//	Templates *template.Template
//	Wrapper   func(*template.Template) (Trans, error)
//
//	container.ComposeGetItemFromTyped[string, Trans]
//	container.ComposeSetItemToTyped[string, Trans]
//	ComposeTranslate[lo.Entry[string, Arg]]
//}
//
//func NewTemplateBlock[Arg any, Trans TranslatableT[Arg]](
//	templates *template.Template,
//	wrapper func(*template.Template) (Trans, error),
//) *TemplateBlock[Arg, Trans] {
//
//	result := &TemplateBlock[Arg, Trans]{
//		Templates: templates,
//		Wrapper:   wrapper,
//	}
//
//	result.ComposeGetItemFromTyped.MapGetT = result
//	result.ComposeSetItemToTyped.MapSetT = result
//
//	result.ComposeTranslate = ComposeTranslate[lo.Entry[string, Arg]]{
//		ComposeTranslatableT: result,
//	}
//
//	return result
//}
//
//func (t *TemplateBlock[Arg, Trans]) TranslateT(arguments lo.Entry[string, Arg]) (string, error) {
//
//	trans, ok, err := t.GetItemT(arguments.Key)
//	if !ok {
//		return "", errors.NewNotFound(arguments.Key)
//	}
//	if err != nil {
//		return "", err
//	}
//
//	return trans.TranslateT(arguments.Value)
//}
//
//func (t *TemplateBlock[Arg, Trans]) GetItemT(key string) (Trans, bool, error) {
//
//	tpl := t.Templates.Lookup(key)
//	if tpl == nil {
//		var zero Trans
//		return zero, false, nil
//	}
//
//	wrap, err := t.Wrapper(tpl)
//	if err != nil {
//		var zero Trans
//		return zero, false, err
//	}
//
//	return wrap, true, nil
//}
//
//func (t *TemplateBlock[Arg, Trans]) IterateT(yield func(string, Trans) bool) {
//
//	for _, tpl := range t.Templates.Templates() {
//
//		wrap, err := t.Wrapper(tpl)
//		if err != nil {
//			// TODO HANDLE ERROR
//			fmt.Println(err)
//			continue
//		}
//
//		if !yield(tpl.Name(), wrap) {
//
//			break
//		}
//	}
//}
