package conversion

import (
	"bytes"
	"text/template"

	"github.com/alumigo/conversion"
)

type Template[Arg any] struct {
	Templates *template.Template
	conversion.ComposeConversion[string]
	conversion.ComposeConversionParameter[Arg, string]
}

func NewTemplate[Arg any](
	Templates *template.Template,
) *Template[Arg] {

	result := &Template[Arg]{
		Templates: Templates,
	}

	result.ComposeConversion.ComposeConversionPart = result
	result.ComposeConversionParameter.ComposeParamTPart = result
	return result
}

func (this *Template[Arg]) CanConvert(value any) (ok bool) {

	_, ok = value.(Arg)
	return

}

func (this *Template[Arg]) ConvertT(value any) (string, bool, error) {

	arg, ok := value.(Arg)

	if !ok {
		return "", false, nil
	}

	result, err := this.ConvertParamT(arg)
	return result, err == nil, err
}

func (this *Template[Arg]) ConvertParamT(value Arg) (string, error) {

	buffer := &bytes.Buffer{}
	err := this.Templates.Execute(buffer, value)
	return buffer.String(), err
}
