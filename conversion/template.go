package conversion

import (
	"bytes"

	"github.com/alumigo/conversion"
	"github.com/alumigo/template"
)

type Template[Arg any] struct {
	Templates template.Template
	conversion.ComposeConvertToType[Arg, string]
	conversion.ComposeAcceptAnyToType[Arg]
	conversion.ComposeTargetType[string]
	conversion.ComposeIterableSelf[conversion.Conversion[Arg, string]]
}

func NewTemplate[Arg any](
	Templates template.Template,
) *Template[Arg] {

	result := &Template[Arg]{
		Templates: Templates,
	}

	result.ComposeConvertToType.Conversion = result
	result.ComposeAcceptAnyToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result
	return result
}

func (this *Template[Arg]) Accept(value Arg) bool {

	return true

}

func (this *Template[Arg]) Convert(value Arg) (string, bool, error) {

	buffer := &bytes.Buffer{}
	err := this.Templates.Execute(buffer, value)
	return buffer.String(), err == nil, err
}
