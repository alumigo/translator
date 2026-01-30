package translatable

//
//import (
//	"reflect"
//	"testing"
//
//	"github.com/samber/lo"
//	"github.com/stretchr/testify/assert"
//)
//
//func TestTypeEnHandler(t *testing.T) {
//
//	type TestInterface interface{}
//	//var Interface TestInterface
//
//	type Test struct {
//		Name       string
//		Age        int
//		unexported string
//	}
//
//	tests := []struct {
//		name   string
//		error  error
//		value  reflect.Type
//		result any
//	}{
//
//		{
//			name:   "int",
//			value:  reflect.TypeOf(int(1)),
//			result: "int",
//		},
//		{
//			name:   "int8",
//			value:  reflect.TypeOf(int8(1)),
//			result: "int",
//		},
//		{
//			name:   "int16",
//			value:  reflect.TypeOf(int16(1)),
//			result: "int",
//		},
//		{
//			name:   "int32",
//			value:  reflect.TypeOf(int32(1)),
//			result: "int",
//		},
//		{
//			name:   "int64",
//			value:  reflect.TypeOf(int64(1)),
//			result: "int",
//		},
//		{
//			name:   "uint",
//			value:  reflect.TypeOf(uint(1)),
//			result: "int",
//		},
//		{
//			name:   "uint8",
//			value:  reflect.TypeOf(uint8(1)),
//			result: "int",
//		},
//		{
//			name:   "uint16",
//			value:  reflect.TypeOf(uint16(1)),
//			result: "int",
//		},
//		{
//			name:   "uint32",
//			value:  reflect.TypeOf(uint32(1)),
//			result: "int",
//		},
//		{
//			name:   "uint64",
//			value:  reflect.TypeOf(uint64(1)),
//			result: "int",
//		},
//		{
//			name:   "uintptr",
//			value:  reflect.TypeOf(uintptr(1)),
//			result: "int",
//		},
//		{
//			name:   "float32",
//			value:  reflect.TypeOf(float32(1)),
//			result: "float",
//		},
//		{
//			name:   "float64",
//			value:  reflect.TypeOf(float64(1)),
//			result: "float",
//		},
//		{
//			name:  "complex64",
//			value: reflect.TypeOf(complex64(complex(3.14, 2.71))),
//
//			result: "number",
//		},
//		{
//			name:   "complex128",
//			value:  reflect.TypeOf(complex(10.0, -5.0)),
//			result: "number",
//		},
//		{
//			name:   "boolean",
//			value:  reflect.TypeOf(true),
//			result: "boolean",
//		},
//		{
//			name:   "string",
//			value:  reflect.TypeOf("string"),
//			result: "string",
//		},
//		{
//			name:   "array",
//			value:  reflect.TypeOf([5]int{}),
//			result: "int[5]",
//		},
//		{
//			name:   "slice",
//			value:  reflect.TypeOf([]int{}),
//			result: "int[]",
//		},
//		{
//			name:   "struct",
//			value:  reflect.TypeOf(Test{}),
//			result: "object",
//		},
//		{
//			name:   "map",
//			value:  reflect.TypeOf(map[string]int{}),
//			result: "map[string]int",
//		},
//		{
//			name:   "channel",
//			value:  reflect.TypeOf(make(chan int)),
//			result: "object",
//		},
//		{
//			name:   "function",
//			value:  reflect.TypeOf(NewTypeEn),
//			result: "object",
//		},
//		{
//			name:   "interface",
//			value:  reflect.TypeOf(new(TestInterface)).Elem(),
//			result: "object",
//		},
//		{
//			name:   "pointer",
//			value:  reflect.TypeOf(lo.ToPtr("C")),
//			result: "string",
//		},
//		{
//			name:   "invalid",
//			value:  reflect.TypeOf(nil),
//			result: "null",
//		},
//		{
//			name:   "invalid",
//			value:  reflect.TypeOf(nil),
//			result: "null",
//		},
//		{
//			name:   "invalid",
//			value:  reflect.TypeOf(nil),
//			result: "null",
//		},
//	}
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//
//			template := NewTypeEn()
//
//			ref := tc.value
//			result, err := template.TranslateReflection(ref)
//			assert.Equal(t, tc.error, err)
//			assert.Equal(t, tc.result, result)
//		})
//	}
//}
