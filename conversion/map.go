package conversion

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	"github.com/samber/lo"
)

// Map handle single template with multiple block.
type Map[Arg any] struct {
	*container.Map[string, Conversion[Arg]]
	conversion.ComposeConvertToType[lo.Entry[string, Arg], string]
}

func NewMap[Arg any](
	value map[string]Conversion[Arg],
) *Map[Arg] {

	result := &Map[Arg]{
		Map: container.NewMap(value),
	}

	result.Map.ComposeSetItemToTyped.MapSet = result
	result.Map.ComposeGetItemFromTyped.MapGet = result
	result.Map.ComposeDeleteItemFromTyped.MapDelete = result
	result.Map.ComposeSetToTyped.Set = result
	result.Map.ComposeGetFromTyped.Get = result

	result.ComposeConvertToType.Conversion = result

	return result
}

func (this *Map[Arg]) Convert(arguments lo.Entry[string, Arg]) (string, bool, error) {

	tpl, ok, err := this.Map.GetItem(arguments.Key)
	if !ok || err != nil {
		return "", ok, err
	}

	return tpl.Convert(arguments.Value)

}

func (this *Map[Arg]) AcceptAny(value any) (ok bool) {

	_, ok = value.(lo.Entry[string, Arg])
	return

}
