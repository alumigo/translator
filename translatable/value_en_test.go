package translatable

import (
	"reflect"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestValueEnHandler(t *testing.T) {

	type TestInterface interface{}
	//var Interface TestInterface

	type Test struct {
		Name       string
		Age        int
		unexported string
	}

	tests := []struct {
		name   string
		error  error
		value  reflect.Value
		result any
	}{

		{
			name:   "int",
			value:  reflect.ValueOf(int(1)),
			result: "1",
		},
		{
			name:   "int8",
			value:  reflect.ValueOf(int8(1)),
			result: "1",
		},
		{
			name:   "int16",
			value:  reflect.ValueOf(int16(1)),
			result: "1",
		},
		{
			name:   "int32",
			value:  reflect.ValueOf(int32(1)),
			result: "1",
		},
		{
			name:   "int64",
			value:  reflect.ValueOf(int64(1)),
			result: "1",
		},
		{
			name:   "uint",
			value:  reflect.ValueOf(uint(1)),
			result: "1",
		},
		{
			name:   "uint8",
			value:  reflect.ValueOf(uint8(1)),
			result: "1",
		},
		{
			name:   "uint16",
			value:  reflect.ValueOf(uint16(1)),
			result: "1",
		},
		{
			name:   "uint32",
			value:  reflect.ValueOf(uint32(1)),
			result: "1",
		},
		{
			name:   "uint64",
			value:  reflect.ValueOf(uint64(1)),
			result: "1",
		},
		{
			name:   "uintptr",
			value:  reflect.ValueOf(uintptr(1)),
			result: "1",
		},
		{
			name:   "float32",
			value:  reflect.ValueOf(float32(1)),
			result: "1",
		},
		{
			name:   "float64",
			value:  reflect.ValueOf(float64(1)),
			result: "1",
		},
		{
			name:  "complex64",
			value: reflect.ValueOf(complex64(complex(3.14, 2.71))),

			result: "(3.14+2.71i)",
		},
		{
			name:   "complex128",
			value:  reflect.ValueOf(complex(10.0, -5.0)),
			result: "(10-5i)",
		},
		{
			name:   "boolean",
			value:  reflect.ValueOf(true),
			result: "true",
		},
		{
			name:   "string long",
			value:  reflect.ValueOf("abcdefghijklmnopqrstuvwxyz"),
			result: "abcdefg...",
		},
		{
			name:   "string short",
			value:  reflect.ValueOf("abcde"),
			result: "abcde",
		},
		{
			name:   "array overflow",
			value:  reflect.ValueOf([10]int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}),
			result: "int[10][10, 20, 30, 40, 50, ...]",
		},
		{
			name:   "array underflow",
			value:  reflect.ValueOf([5]int{10, 20, 30, 40, 50}),
			result: "int[5][10, 20, 30, 40, 50]",
		},
		{
			name:   "slice overflow",
			value:  reflect.ValueOf([]int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}),
			result: "int[](10)[10, 20, 30, 40, 50, ...]",
		},
		{
			name:   "slice underflow",
			value:  reflect.ValueOf([]int{10, 20, 30, 40, 50}),
			result: "int[](5)[10, 20, 30, 40, 50]",
		},
		{
			name:   "struct",
			value:  reflect.ValueOf(Test{}),
			result: "object",
		},
		{
			name: "map overflow",
			value: reflect.ValueOf(map[int]string{
				10:  "abcdefghijklmnopqrstuvwxyz",
				20:  "abcdefghijklmnopqrstuvwxyz",
				30:  "abcdefghijklmnopqrstuvwxyz",
				40:  "abcdefghijklmnopqrstuvwxyz",
				50:  "abcdefghijklmnopqrstuvwxyz",
				60:  "abcdefghijklmnopqrstuvwxyz",
				70:  "abcdefghijklmnopqrstuvwxyz",
				80:  "abcdefghijklmnopqrstuvwxyz",
				90:  "abcdefghijklmnopqrstuvwxyz",
				100: "abcdefghijklmnopqrstuvwxyz",
			}),
			result: "map[int]string(10)[10:abcdefg..., 20:abcdefg..., 30:abcdefg..., 40:abcdefg..., 50:abcdefg..., ...]",
		},
		{
			name: "map underflow",
			value: reflect.ValueOf(map[int]string{
				10: "abcdefghijklmnopqrstuvwxyz",
				20: "abcdefghijklmnopqrstuvwxyz",
				30: "abcdefghijklmnopqrstuvwxyz",
				40: "abcdefghijklmnopqrstuvwxyz",
				50: "abcdefghijklmnopqrstuvwxyz",
			}),
			result: "map[int]string(5)[10:abcdefg..., 20:abcdefg..., 30:abcdefg..., 40:abcdefg..., 50:abcdefg...]",
		},
		{
			name:   "channel",
			value:  reflect.ValueOf(make(chan int)),
			result: "object",
		},
		{
			name:   "function",
			value:  reflect.ValueOf(NewTypeEn),
			result: "object",
		},
		{
			name:   "interface",
			value:  reflect.ValueOf(new(TestInterface)).Elem(),
			result: "object",
		},
		{
			name:   "pointer",
			value:  reflect.ValueOf(lo.ToPtr("C")),
			result: "C",
		},
		{
			name:   "pointer nil(string)",
			value:  reflect.ValueOf(func() (res *string) { return }()),
			result: "",
		},
		{
			name:   "pointer nil",
			value:  reflect.ValueOf(func() (res any) { return }()),
			result: "null",
		},
		{
			name:   "invalid",
			value:  reflect.ValueOf(nil),
			result: "null",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			types := NewTypeEn()

			template := NewValueEn(types.TranslateValue)

			ref := tc.value
			result, err := template.TranslateReflection(ref)
			assert.Equal(t, tc.error, err)
			assert.Equal(t, tc.result, result)
		})
	}
}
