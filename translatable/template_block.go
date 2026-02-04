package translatable

import (
	"fmt"
	"text/template"

	"github.com/aeralia/errors/errors"
	"github.com/aeralia/value/container"
	"github.com/samber/lo"
)

// TODO REMOVE
var _ = func() container.MapGetT[string, TranslatableT[any]] {

	return &TemplateBlock[any, TranslatableT[any]]{}
}()

// TODO REMOVE
var _ = func() TranslatableT[lo.Entry[string, int]] {

	return &TemplateBlock[int, TranslatableT[int]]{}
}()

type TemplateBlock[Arg any, Trans TranslatableT[Arg]] struct {
	Templates *template.Template
	Wrapper   func(*template.Template) (Trans, error)
	//
	container.ComposeMapContainer[string, Trans]
	ComposeTranslate[lo.Entry[string, Arg]]
}

func NewTemplateBlock[Arg any, Trans TranslatableT[Arg]](
	templates *template.Template,
	wrapper func(*template.Template) (Trans, error),
) *TemplateBlock[Arg, Trans] {

	result := &TemplateBlock[Arg, Trans]{
		Templates: templates,
		Wrapper:   wrapper,
	}

	result.ComposeMapContainer = container.ComposeMapContainer[string, Trans]{
		MapContainerT: result,
	}

	result.ComposeTranslate = ComposeTranslate[lo.Entry[string, Arg]]{
		ComposeTranslatableT: result,
	}

	return result
}

func (t *TemplateBlock[Arg, Trans]) TranslateT(arguments lo.Entry[string, Arg]) (string, error) {

	trans, ok, err := t.GetItemT(arguments.Key)
	if !ok {
		return "", errors.NewNotFound(arguments.Key)
	}
	if err != nil {
		return "", err
	}

	return trans.TranslateT(arguments.Value)
}

func (t *TemplateBlock[Arg, Trans]) GetItemT(key string) (Trans, bool, error) {

	tpl := t.Templates.Lookup(key)
	if tpl == nil {
		var zero Trans
		return zero, false, nil
	}

	wrap, err := t.Wrapper(tpl)
	if err != nil {
		var zero Trans
		return zero, false, err
	}

	return wrap, true, nil
}

// func (t *TemplateBlock[T]) IterateTZ(yield func(string, T, error) bool) {
//
//		for _, _, _ = range t.IterateTZ {
//
//		}
//	}
func (t *TemplateBlock[Arg, Trans]) IterateT(yield func(string, Trans) bool) {

	for _, tpl := range t.Templates.Templates() {

		wrap, err := t.Wrapper(tpl)
		if err != nil {
			// TODO HANDLE ERROR
			fmt.Println(err)
			continue
		}

		if !yield(tpl.Name(), wrap) {

			break
		}
	}
}
