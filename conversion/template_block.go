package conversion

import (
	"github.com/alumigo/strings/template"
)

func NewTemplateBlock[Arg any](
	tpl template.Template,
	wrapper func(template.Template) (Conversion[Arg], error),
) (*Map[Arg], error) {

	templates := make(map[string]Conversion[Arg])
	for _, value := range tpl.Templates() {

		wrapped, err := wrapper(value)

		if err != nil {

			return nil, err
		}

		templates[value.Name()] = wrapped
	}

	return NewMap[Arg](templates), nil
}

func NewTemplateBlockDefault[Arg any](
	tpl template.Template,
) (*Map[Arg], error) {

	return NewTemplateBlock[Arg](tpl, func(t template.Template) (Conversion[Arg], error) {
		return NewTemplate[Arg](t), nil
	})
}
