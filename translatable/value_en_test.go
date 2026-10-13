package translatable

//
//import (
//	"encoding/json"
//	"testing"
//	"time"
//
//	"github.com/alumigo/function"
//	"github.com/samber/lo"
//	"github.com/stretchr/testify/assert"
//)
//
//func TestValueEnHandler(t *testing.T) {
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
//		value  any
//		result any
//	}{
//
//		{
//			name:   "int",
//			value:  int(1),
//			result: "1",
//		},
//		{
//			name:   "int8",
//			value:  int8(1),
//			result: "1",
//		},
//		{
//			name:   "int16",
//			value:  int16(1),
//			result: "1",
//		},
//		{
//			name:   "int32",
//			value:  int32(1),
//			result: "1",
//		},
//		{
//			name:   "int64",
//			value:  int64(1),
//			result: "1",
//		},
//		{
//			name:   "uint",
//			value:  uint(1),
//			result: "1",
//		},
//		{
//			name:   "uint8",
//			value:  uint8(1),
//			result: "1",
//		},
//		{
//			name:   "uint16",
//			value:  uint16(1),
//			result: "1",
//		},
//		{
//			name:   "uint32",
//			value:  uint32(1),
//			result: "1",
//		},
//		{
//			name:   "uint64",
//			value:  uint64(1),
//			result: "1",
//		},
//		{
//			name:   "uintptr",
//			value:  uintptr(1),
//			result: "1",
//		},
//		{
//			name:   "float32",
//			value:  float32(1),
//			result: "1",
//		},
//		{
//			name:   "float64",
//			value:  float64(1),
//			result: "1",
//		},
//		{
//			name:  "complex64",
//			value: complex64(complex(3.14, 2.71)),
//
//			result: "(3.14+2.71i)",
//		},
//		{
//			name:   "complex128",
//			value:  complex(10.0, -5.0),
//			result: "(10-5i)",
//		},
//		{
//			name:   "boolean",
//			value:  true,
//			result: "true",
//		},
//		{
//			name:   "string long",
//			value:  "abcdefghijklmnopqrstuvwxyz",
//			result: "abcdefg...",
//		},
//		{
//			name:   "string short",
//			value:  "abcde",
//			result: "abcde",
//		},
//		{
//			name:   "array overflow",
//			value:  [10]int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100},
//			result: "int[10][10, 20, 30, 40, 50, ...]",
//		},
//		{
//			name:   "array underflow",
//			value:  [5]int{10, 20, 30, 40, 50},
//			result: "int[5][10, 20, 30, 40, 50]",
//		},
//		{
//			name:   "slice overflow",
//			value:  []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100},
//			result: "int[](10)[10, 20, 30, 40, 50, ...]",
//		},
//		{
//			name:   "slice underflow",
//			value:  []int{10, 20, 30, 40, 50},
//			result: "int[](5)[10, 20, 30, 40, 50]",
//		},
//		{
//			name:   "struct",
//			value:  Test{},
//			result: "object",
//		},
//		{
//			name: "map overflow",
//			value: map[int]string{
//				10:  "abcdefghijklmnopqrstuvwxyz",
//				20:  "abcdefghijklmnopqrstuvwxyz",
//				30:  "abcdefghijklmnopqrstuvwxyz",
//				40:  "abcdefghijklmnopqrstuvwxyz",
//				50:  "abcdefghijklmnopqrstuvwxyz",
//				60:  "abcdefghijklmnopqrstuvwxyz",
//				70:  "abcdefghijklmnopqrstuvwxyz",
//				80:  "abcdefghijklmnopqrstuvwxyz",
//				90:  "abcdefghijklmnopqrstuvwxyz",
//				100: "abcdefghijklmnopqrstuvwxyz",
//			},
//			result: "map[int]string(10)[10:abcdefg..., 20:abcdefg..., 30:abcdefg..., 40:abcdefg..., 50:abcdefg..., ...]",
//		},
//		{
//			name: "map underflow",
//			value: map[int]string{
//				10: "abcdefghijklmnopqrstuvwxyz",
//				20: "abcdefghijklmnopqrstuvwxyz",
//				30: "abcdefghijklmnopqrstuvwxyz",
//				40: "abcdefghijklmnopqrstuvwxyz",
//				50: "abcdefghijklmnopqrstuvwxyz",
//			},
//			result: "map[int]string(5)[10:abcdefg..., 20:abcdefg..., 30:abcdefg..., 40:abcdefg..., 50:abcdefg...]",
//		},
//		{
//			name:   "channel",
//			value:  make(chan int),
//			result: "object",
//		},
//		{
//			name:   "function",
//			value:  time.Parse,
//			result: "object",
//		},
//		{
//			name:   "interface",
//			value:  json.Unmarshaler(&time.Time{}),
//			result: "object",
//		},
//		{
//			name:   "pointer",
//			value:  lo.ToPtr("C"),
//			result: "C",
//		},
//		{
//			name:   "pointer nil(string)",
//			value:  func() (res *string) { return }(),
//			result: "",
//		},
//		{
//			name:   "pointer nil",
//			value:  func() (res any) { return }(),
//			result: "null",
//		},
//		{
//			name:   "invalid",
//			value:  nil,
//			result: "null",
//		},
//	}
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//
//			types := function.ReturnOrPanic(NewTypeTemplateEn())
//
//			template := function.ReturnOrPanic(NewValueTemplateEn(func(value any) (string, error) {
//				return types.Translate(value)
//			}))
//
//			ref := tc.value
//			result, err := template.Translate(ref)
//			assert.Equal(t, tc.error, err)
//			assert.Equal(t, tc.result, result)
//		})
//	}
//}
