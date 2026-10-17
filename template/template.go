package template

import _ "embed"

//go:embed type_en.tpl
var TypeEn string

//go:embed type_en_go.tpl
var TypeEnGo string

//go:embed value_en.tpl
var ValueEn string
