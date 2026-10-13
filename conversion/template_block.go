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

//
//// TemplateBlock handle single template with multiple block.
//type TemplateBlock[Arg any, WrapperParam any] struct {
//	Templates *template.Template
//	Wrapper   func(*template.Template) (Conversion[WrapperParam], error)
//
//	container.ComposeGetItemFromTyped[string, Conversion[WrapperParam]]
//	conversion.ComposeConversion[string]
//	conversion.ComposeConversionParameter[lo.Entry[string, Arg], string]
//}
//
//func NewTemplateBlock[Arg any, WrapperParam any](
//	templates *template.Template,
//	wrapper func(*template.Template) (Conversion[WrapperParam], error),
//) *TemplateBlock[Arg, WrapperParam] {
//
//	result := &TemplateBlock[Arg, WrapperParam]{
//		Templates: templates,
//		Wrapper:   wrapper,
//	}
//
//	result.ComposeGetItemFromTyped.MapGetT = result
//	result.ComposeConversionParameter.ComposeParamTPart = result
//
//	return result
//}
//
//func (this *TemplateBlock[Arg, Trans]) ConvertParamT(arguments lo.Entry[string, Arg]) (string, error) {
//
//	tpl := this.Templates.Lookup(arguments.Key)
//	if tpl == nil {
//		return "", errors.NewNotFound(arguments.Key)
//	}
//
//	buffer := &bytes.Buffer{}
//	err := tpl.Execute(buffer, arguments.Value)
//	return buffer.String(), err
//
//}
//
//func (this *TemplateBlock[Arg, Trans]) CanConvert(value any) (ok bool) {
//
//	_, ok = value.(lo.Entry[string, Arg])
//	return
//
//}
//
//func (this *TemplateBlock[Arg, Trans]) ConvertT(value any) (string, bool, error) {
//
//	arg, ok := value.(lo.Entry[string, Arg])
//	if !ok {
//		return "", false, nil
//	}
//
//	result, err := this.ConvertParamT(arg)
//	return result, err == nil, err
//
//}
//
//func (this *TemplateBlock[Arg, WrapperParam]) GetItemT(key string) (Conversion[WrapperParam], bool, error) {
//
//	var zero Conversion[WrapperParam]
//	tpl := this.Templates.Lookup(key)
//	if tpl == nil {
//		return zero, false, nil
//	}
//
//	wrap, err := this.Wrapper(tpl)
//	if err != nil {
//		return zero, false, err
//	}
//
//	return wrap, true, nil
//}
//
//func (this *TemplateBlock[Arg, WrapperParam]) IterateT(yield func(string, Conversion[WrapperParam]) bool) {
//
//	for _, tpl := range this.Templates.Templates() {
//
//		wrap, err := this.Wrapper(tpl)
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
