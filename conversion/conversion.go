package conversion

import "github.com/alumigo/conversion"

type Conversion[Parameter any] interface {
	conversion.ParameterT[Parameter, string]
}
