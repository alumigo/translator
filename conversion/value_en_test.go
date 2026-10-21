package conversion

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/alumigo/function"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestValueEnHandler(t *testing.T) {

	type Test struct {
		Name       string
		Age        int
		unexported string
	}

	tests := []struct {
		name         string
		value        any
		expectError  error
		expectResult any
		expectOk     bool
	}{

		{
			name:         "int",
			value:        int(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "int8",
			value:        int8(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "int16",
			value:        int16(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "int32",
			value:        int32(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "int64",
			value:        int64(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "uint",
			value:        uint(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "uint8",
			value:        uint8(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "uint16",
			value:        uint16(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "uint32",
			value:        uint32(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "uint64",
			value:        uint64(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "uintptr",
			value:        uintptr(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "float32",
			value:        float32(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:         "float64",
			value:        float64(1),
			expectResult: "1",
			expectOk:     true,
		},
		{
			name:  "complex64",
			value: complex64(complex(3.14, 2.71)),

			expectResult: "(3.14+2.71i)",
			expectOk:     true,
		},
		{
			name:         "complex128",
			value:        complex(10.0, -5.0),
			expectResult: "(10-5i)",
			expectOk:     true,
		},
		{
			name:         "boolean",
			value:        true,
			expectResult: "true",
			expectOk:     true,
		},
		{
			name:         "string long",
			value:        "abcdefghijklmnopqrstuvwxyz",
			expectResult: "abcdefg...",
			expectOk:     true,
		},
		{
			name:         "string short",
			value:        "abcde",
			expectResult: "abcde",
			expectOk:     true,
		},
		{
			name:         "array overflow",
			value:        [10]int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100},
			expectResult: "int[10][10, 20, 30, 40, 50, ...]",
			expectOk:     true,
		},
		{
			name:         "array underflow",
			value:        [5]int{10, 20, 30, 40, 50},
			expectResult: "int[5][10, 20, 30, 40, 50]",
			expectOk:     true,
		},
		{
			name:         "slice overflow",
			value:        []int{10, 20, 30, 40, 50, 60, 70, 80, 90, 100},
			expectResult: "int[](10)[10, 20, 30, 40, 50, ...]",
			expectOk:     true,
		},
		{
			name:         "slice underflow",
			value:        []int{10, 20, 30, 40, 50},
			expectResult: "int[](5)[10, 20, 30, 40, 50]",
			expectOk:     true,
		},
		{
			name:         "struct",
			value:        Test{},
			expectResult: "object",
			expectOk:     true,
		},
		{
			name: "map overflow",
			value: map[int]string{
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
			},
			expectResult: "map[int]string(10)[10:abcdefg..., 20:abcdefg..., 30:abcdefg..., 40:abcdefg..., 50:abcdefg..., ...]",
			expectOk:     true,
		},
		{
			name: "map underflow",
			value: map[int]string{
				10: "abcdefghijklmnopqrstuvwxyz",
				20: "abcdefghijklmnopqrstuvwxyz",
				30: "abcdefghijklmnopqrstuvwxyz",
				40: "abcdefghijklmnopqrstuvwxyz",
				50: "abcdefghijklmnopqrstuvwxyz",
			},
			expectResult: "map[int]string(5)[10:abcdefg..., 20:abcdefg..., 30:abcdefg..., 40:abcdefg..., 50:abcdefg...]",
			expectOk:     true,
		},
		{
			name:         "channel",
			value:        make(chan int),
			expectResult: "object",
			expectOk:     true,
		},
		{
			name:         "function",
			value:        time.Parse,
			expectResult: "object",
			expectOk:     true,
		},
		{
			name:         "interface",
			value:        json.Unmarshaler(&time.Time{}),
			expectResult: "object",
			expectOk:     true,
		},
		{
			name:         "pointer",
			value:        lo.ToPtr("C"),
			expectResult: "C",
			expectOk:     true,
		},
		{
			name:         "pointer nil(string)",
			value:        func() (res *string) { return }(),
			expectResult: "",
			expectOk:     true,
		},
		{
			name:         "pointer nil",
			value:        func() (res any) { return }(),
			expectResult: "null",
			expectOk:     true,
		},
		{
			name:         "invalid",
			value:        nil,
			expectResult: "null",
			expectOk:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			value := function.ReturnOrPanic(NewValueEn())

			ref := tc.value
			result, ok, err := value.Convert(ref)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)
			assert.Equal(t, tc.expectResult, result)
		})
	}
}
