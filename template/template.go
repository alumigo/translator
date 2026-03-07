package template

import "embed"

type TemplateType string

const TemplateTypeEn TemplateType = "type_en.tpl"
const TemplateTypeEnGo TemplateType = "type_en_go.tpl"

type TemplateName string

const TemplateNameValueEn TemplateName = "value_en.tpl"

//go:embed *.tpl
var Template embed.FS
