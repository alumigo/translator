{{define "int"}}
    {{- "int" -}}
{{end}}

{{define "int8"}}
    {{- "int8" -}}
{{end}}

{{define "int16"}}
    {{- "int16" -}}
{{end}}

{{define "int32"}}
    {{- "int32" -}}
{{end}}

{{define "int64"}}
    {{- "int64" -}}
{{end}}

{{define "uint"}}
    {{- "uint" -}}
{{end}}

{{define "uint8"}}
    {{- "uint8" -}}
{{end}}

{{define "uint16"}}
    {{- "uint16" -}}
{{end}}

{{define "uint32"}}
    {{- "uint32" -}}
{{end}}

{{define "uint64"}}
    {{- "uint64" -}}
{{end}}

{{define "uintptr"}}
    {{- "uintptr" -}}
{{end}}

{{define "float32"}}
    {{- "float32" -}}
{{end}}

{{define "float64"}}
    {{- "float64" -}}
{{end}}

{{define "complex64"}}
    {{- "complex64" -}}
{{end}}

{{define "complex128"}}
    {{- "complex128" -}}
{{end}}

{{define "string"}}
    {{- "string" -}}
{{end}}

{{define "bool"}}
    {{- "boolean" -}}
{{end}}

{{define "array"}} {{- /*gotype: reflect.reflectType*/ -}}
    []{{type  .Elem -}}
{{end}}

{{define "slice"}} {{- /*gotype: reflect.reflectType*/ -}}
    []{{type  .Elem -}}
{{end}}

{{define "struct"}} {{- /*gotype: reflect.reflectType*/ -}}
    {{- .Name -}}
{{end}}

{{define "map"}} {{- /*gotype: reflect.reflectType*/ -}}
    map[{{type .Key -}}]{{type  .Elem -}}
{{end}}

{{define "chan"}}
    {{- "channel" -}}
{{end}}

{{define "func"}}
    {{- "function" -}}
{{end}}

{{define "interface"}} {{- /*gotype: reflect.reflectType*/ -}}
    {{- .Name -}}
{{end}}

{{define "invalid"}}
    {{- "null" -}}
{{end}}

{{define "ptr"}}
    {{- "*" -}} {{- type  .Elem -}}
{{end}}

{{define "unsafe.Pointer"}}
    {{- "unsafe.Pointer" -}}
{{end}}