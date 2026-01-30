package translatable

import (
	"github.com/aeralia/errors/errors"
)

type ComposeTranslate[Id any, Arg any] struct {
	ComposeTranslatableT[Id, Arg]
}

func (t *ComposeTranslate[Id, Arg]) Translate(key any, arguments any) (string, error) {

	assertedKey, ok := key.(Id)
	if !ok {
		return "", errors.NewArgument("key", errors.NewTypeFromValue(assertedKey, key, nil))
	}

	assertedValue, ok := arguments.(Arg)
	if !ok {
		return "", errors.NewArgument("value", errors.NewTypeFromValue(assertedValue, key, nil))
	}

	return t.TranslateT(assertedKey, assertedValue)
}
