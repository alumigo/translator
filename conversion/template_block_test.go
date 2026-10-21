package conversion

import (
	"testing"
	"text/template"

	template2 "github.com/alumigo/template"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

func TestTemplateBlockCompatibility(t *testing.T) {

	//	var _ container.MapGet[string, Conversion[any]] = &TemplateBlock[string, any]{}
	//	var _ Conversion[lo.Entry[string, any]] = &TemplateBlock[any, string]{}
	//
}

func TestTemplateBlock(t *testing.T) {

	tests := []struct {
		name             string
		template         string
		argument         any
		expectResult     string
		expectError      error
		expectOk         bool
		expectCanConvert bool
		expectGetError   error
		expectGetOk      bool
	}{

		{
			name: "int",
			template: `
{{define "type"}}
   {{- . -}}
{{end}}
`,
			argument: lo.Entry[string, any]{
				Key:   "type",
				Value: 1,
			},
			expectCanConvert: true,
			expectResult:     "1",
			expectOk:         true,
			expectGetOk:      true,
		},
		{
			name: "not found",
			template: `
{{define "type"}}
   {{- . -}}
{{end}}
`,
			argument: lo.Entry[string, any]{
				Key: "notfound",
			},
			expectCanConvert: true,
			expectError:      nil,
			expectOk:         false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			tmpl := template.New("name")
			{
				_, err := tmpl.Parse(tc.template)
				assert.NoError(t, err)
			}

			block, err := NewTemplateBlock[any](template2.NewText(tmpl), func(t template2.Template) (Conversion[any], error) {
				return NewTemplate[any](t), nil
			})

			assert.NoError(t, err)

			ok := block.AcceptAny(tc.argument)

			assert.Equal(t, tc.expectCanConvert, ok)

			if !ok {
				return
			}

			argument := tc.argument.(lo.Entry[string, any])

			result, ok, err := block.Convert(argument)
			assert.Equal(t, tc.expectResult, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)

			{
				item, ok1, err1 := block.GetItem(argument.Key)
				assert.Equal(t, tc.expectError, err)
				assert.Equal(t, ok1, tc.expectGetOk)
				assert.Equal(t, err1, tc.expectGetError)

				if ok1 && err1 != nil {
					result, ok, err = item.Convert(argument.Value)
					assert.Equal(t, tc.expectResult, result)
					assert.Equal(t, tc.expectOk, ok)
					assert.Equal(t, tc.expectError, err)
				}
			}
		})
	}
}
