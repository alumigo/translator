package conversion

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/samber/lo"
)

// Map handle single template with multiple block.
type Map[Arg any] struct {
	*container.Map[string, Conversion[Arg]]
	//conversion.ComposeConvertTo[string]
	conversion.ComposeConvertToType[lo.Entry[string, Arg], string]
}

func NewMap[Arg any](
	value map[string]Conversion[Arg],
) *Map[Arg] {

	result := &Map[Arg]{
		Map: container.NewMap(value),
	}

	result.Map.ComposeSetItemToTyped.MapSetT = result
	result.Map.ComposeGetItemFromTyped.MapGetT = result
	result.Map.ComposeDeleteItemFromTyped.MapDeleteT = result
	result.Map.ComposeSetToTyped.SetT = result
	result.Map.ComposeGetFromTyped.GetT = result

	//result.ComposeConvertTo.ComposeConversionPart = result
	result.ComposeConvertToType.Conversion = result

	return result
}

func (this *Map[Arg]) Convert(arguments lo.Entry[string, Arg]) (string, bool, error) {

	tpl, ok, err := this.Map.GetItemT(arguments.Key)
	if !ok || err != nil {
		return "", ok, err
	}
	//if !ok {
	//	return "", false, nil
	//}

	//if !ok {
	//	return "", false, errors.NewNotFound(arguments.Key)
	//}

	return tpl.Convert(arguments.Value)

}

func (this *Map[Arg]) AcceptAny(value any) (ok bool) {

	_, ok = value.(lo.Entry[string, Arg])
	return

}

//func (this *Map[Arg]) ConvertAny(value any) (any, bool, error) {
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
