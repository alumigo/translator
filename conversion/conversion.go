package conversion

import "github.com/alumigo/conversion"

type Conversion[Parameter any] interface {
	conversion.ConversionT[string]
	Translate(Parameter) (string, error)
}
