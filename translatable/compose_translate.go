package translatable

import (
	"github.com/alumigo/errors"

	"github.com/alumigo/value"
)

type ComposeTranslate[Arg any] struct {
	ComposeTranslatableT[Arg]
}

func (t *ComposeTranslate[Arg]) Translate(arguments any) (string, error) {

	assertedValue, ok := value.TypeCompatible[Arg](arguments)
	if !ok {
		return "", errors.NewArgument("value", errors.NewTypeFromValue(assertedValue, arguments, nil))
	}

	return t.TranslateT(assertedValue)
}
