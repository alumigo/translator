package conversion

import (
	"bytes"

	"github.com/alumigo/conversion"
	"github.com/alumigo/template"
)

type Template[Arg any] struct {
	Templates template.Template
	//conversion.ComposeConvertTo[string]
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

	//result.ComposeConvertTo.ComposeConversionPart = result
	result.ComposeConvertToType.Conversion = result
	result.ComposeAcceptAnyToType.Conversion = result
	result.ComposeIterableSelf.Conversion = result
	return result
}

func (this *Template[Arg]) Accept(value Arg) bool {

	//_, ok = value.(Arg)
	return true

}

//func (this *Template[Arg]) ConvertTo(value any) (string, bool, error) {
//
//	arg, ok := value.(Arg)
//
//	if !ok {
//		return "", false, nil
//	}
//
//	result /* ok1,*/, err := this.ConvertParamT(arg)
//	return result, err == nil, err
//}

func (this *Template[Arg]) Convert(value Arg) (string, bool, error) {

	buffer := &bytes.Buffer{}
	err := this.Templates.Execute(buffer, value)
	return buffer.String(), err == nil, err
}
