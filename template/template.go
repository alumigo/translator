package template

import _ "embed"

//type TemplateType string

//const TemplateTypeEn string = "type_en.tpl"
//const TemplateTypeEnGo string = "type_en_go.tpl"

//type TemplateName string

// const TemplateNameValueEn string = "value_en.tpl"
//
////go:embed *.tpl
//var Template embed.FS

//go:embed type_en.tpl
var TypeEn string

//go:embed type_en_go.tpl
var TypeEnGo string

//go:embed value_en.tpl
var ValueEn string
