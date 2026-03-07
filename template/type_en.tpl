{{define "int"}}
    {{- "int" -}}
{{end}}

{{define "int8"}}
    {{- "int" -}}
{{end}}

{{define "int16"}}
    {{- "int" -}}
{{end}}

{{define "int32"}}
    {{- "int" -}}
{{end}}

{{define "int64"}}
    {{- "int" -}}
{{end}}

{{define "uint"}}
    {{- "int" -}}
{{end}}

{{define "uint8"}}
    {{- "int" -}}
{{end}}

{{define "uint16"}}
    {{- "int" -}}
{{end}}

{{define "uint32"}}
    {{- "int" -}}
{{end}}

{{define "uint64"}}
    {{- "int" -}}
{{end}}

{{define "uintptr"}}
    {{- "int" -}}
{{end}}

{{define "float32"}}
    {{- "float" -}}
{{end}}

{{define "float64"}}
    {{- "float" -}}
{{end}}

{{define "complex64"}}
    {{- "number" -}}
{{end}}

{{define "complex128"}}
    {{- "number" -}}
{{end}}

{{define "string"}}
    {{- "string" -}}
{{end}}

{{define "bool"}}
    {{- "boolean" -}}
{{end}}

{{define "invalid"}}
    {{- "null" -}}
{{end}}

{{define "array"}} {{- /*gotype: reflect.reflectType*/ -}}
    {{- type  .Type.Elem -}} [ {{- .Type.Len -}} ]
    {{- "" -}}
{{end}}

{{define "slice"}} {{- /*gotype: reflect.reflectType*/ -}}
    {{type  .Type.Elem -}}[]
    {{- "" -}}
{{end}}

{{define "struct" -}}
    object
{{- end}}

{{define "map"}}  {{- /*gotype: reflect.reflectType*/ -}}
    map[{{type .Type.Key -}}]{{type  .Type.Elem -}}
{{end}}

{{define "chan"}}
    {{- "object" -}}
{{end}}

{{define "func"}}
    {{- "object" -}}
{{end}}


{{define "interface"}}
    {{- "object" -}}
{{end}}

{{define "ptr"}}
    {{- type  .Type.Elem -}}
{{end}}

{{define "unsafe.Pointer"}}
    {{- "unsafe.Pointer" -}}
{{end}}
