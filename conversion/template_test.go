package conversion

import (
	"testing"
	"text/template"

	template2 "github.com/alumigo/strings/template"
	"github.com/stretchr/testify/assert"
)

func TestTemplateCompatibility(t *testing.T) {

	var _ Conversion[string] = &Template[string]{}
	var _ Conversion[struct{ Name string }] = &Template[struct{ Name string }]{}
}

func TestTemplate(t *testing.T) {

	tests := []struct {
		name         string
		value        any
		template     string
		expectResult string
		expectOk     bool
		expectError  error
	}{
		{
			name: "valid type",
			value: struct {
				Name string
			}{Name: "Alice"},
			template:     "{{ .Name }}",
			expectResult: "Alice",
			expectOk:     true,
		},
		{
			name:     "wrong type",
			value:    123,
			template: "{{ .Name }}",

			expectResult: "",
			expectOk:     false,
		},
		{
			name:  "nested template",
			value: 123,
			template: `
{{define "type"}}
    {{- .Name -}}
{{end}}
`,
			expectResult: "",
			expectOk:     false,
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			tmpl := template2.NewText(template.New("name"))
			{
				_, err := tmpl.Parse(tc.template)
				assert.NoError(t, err)
			}

			converter := NewTemplate[struct {
				Name string
			}](tmpl)

			assert.Equal(t, tc.expectOk, converter.CanConvert(tc.value))

			result, ok, err := converter.ConvertT(tc.value)
			assert.Equal(t, tc.expectResult, result)
			assert.Equal(t, tc.expectOk, ok)
			assert.Equal(t, tc.expectError, err)

		})
	}
}
