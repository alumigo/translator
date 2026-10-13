package translatable

//
//import (
//	"testing"
//	"text/template"
//
//	"github.com/alumigo/errors"
//	"github.com/samber/lo"
//	"github.com/stretchr/testify/assert"
//)
//
//func TestTypeEnHandler(t *testing.T) {
//
//	tests := []struct {
//		name         string
//		error        error
//		template     string
//		templateName string
//		templateArg  any
//		result       string
//	}{
//
//		{
//			name: "int",
//			template: `
//{{define "type"}}
//    {{- . -}}
//{{end}}
//`,
//			templateName: "type",
//			templateArg:  1,
//			result:       "1",
//		},
//		{
//			name: "not found",
//			template: `
//{{define "type"}}
//    {{- . -}}
//{{end}}
//`,
//			templateName: "notfound",
//			error:        errors.NewNotFound("notfound"),
//		},
//	}
//
//	for _, tc := range tests {
//		t.Run(tc.name, func(t *testing.T) {
//
//			tmpl := template.New("name")
//			_, err := tmpl.Parse(tc.template)
//			assert.NoError(t, err)
//
//			block := NewTemplateBlock[any](tmpl, func(template *template.Template) (TranslatableT[any], error) {
//				return NewTemplate[any](template), nil
//			})
//
//			result, err := block.TranslateT(lo.Entry[string, any]{
//				Key:   tc.templateName,
//				Value: tc.templateArg,
//			})
//			assert.Equal(t, tc.error, err)
//			assert.Equal(t, tc.result, result)
//		})
//	}
//}
