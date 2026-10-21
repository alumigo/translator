package conversion

import "github.com/alumigo/conversion"

type Conversion[Parameter any] interface {
	conversion.Conversion[Parameter, string]
}
