{{define "int"}} 
    {{- .Value -}}
{{end}}

{{define "int8"}} 
    {{- .Value -}}
{{end}}

{{define "int16"}} 
    {{- .Value -}}
{{end}}

{{define "int32"}} 
    {{- .Value -}}
{{end}}

{{define "int64"}} 
    {{- .Value -}}
{{end}}

{{define "uint"}} 
    {{- .Value -}}
{{end}}

{{define "uint8"}} 
    {{- .Value -}}
{{end}}

{{define "uint16"}} 
    {{- .Value -}}
{{end}}

{{define "uint32"}} 
    {{- .Value -}}
{{end}}

{{define "uint64"}} 
    {{- .Value -}}
{{end}}

{{define "uintptr"}} 
    {{- .Value -}}
{{end}}

{{define "float32"}} 
    {{- .Value -}}
{{end}}

{{define "float64"}} 
    {{- .Value -}}
{{end}}

{{define "complex64"}} 
    {{- .Value -}}
{{end}}

{{define "complex128"}} 
    {{- .Value -}}
{{end}}

{{define "string"}}  
    {{- stringTruncate .Value -}}
{{end}}

{{define "bool" -}}
    {{  .Value -}}
{{end}}

{{define "invalid"}}   
    {{- "null" -}}
{{end}}

{{define "array"}}

    {{- $lastIndex := itemsMax -}}

    {{- type .Value -}}
    {{- "[" -}}

    {{- range $index, $value :=  .Value -}}

        {{- if le $index $lastIndex -}}
            {{- value $value -}}

            {{- if ne $index $lastIndex -}}
                {{- ", " -}}
            {{- end -}}
        {{end}}

        {{- if gt $index $lastIndex -}}
            {{- ", ..." -}}
            {{break}}
        {{- end -}}

    {{- end -}}

    {{- "]" -}}

{{end}}

{{define "slice"}}

    {{- $lastIndex := itemsMax -}}

    {{- type .Value -}}

    ( {{- len .Value -}} )
    {{- "[" -}}

    {{- range $index, $value :=  .Value -}}

        {{- if le $index $lastIndex -}}
            {{- value $value -}}

            {{- if ne $index $lastIndex -}}
                {{- ", " -}}
            {{- end -}}
        {{end}}

        {{- if gt $index $lastIndex -}}
            {{- ", ..." -}}
            {{break}}
        {{- end -}}

    {{- end -}}

    {{- "]" -}}

{{end}}

{{define "struct"}} 
    {{- "object" -}}
{{end}}

{{define "map"}}
    {{- $lastIndex := itemsMax -}}
    {{- $index := 0 -}}

    {{- type .Value -}}

    ( {{- len .Value -}} )
    {{- "[" -}}

    {{- range $key, $value :=  .Value -}}

        {{- if le $index $lastIndex -}}
            {{- value $key -}} : {{- value $value -}}

            {{- if ne $index $lastIndex -}}
                {{- ", " -}}
            {{- end -}}
        {{end}}

        {{- if gt $index $lastIndex -}}
            {{- ", ..." -}}
            {{break}}
        {{- end -}}

        {{ $index = add $index 1}}

    {{- end -}}

    {{- "]" -}}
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
    {{- value (dereference .Value) -}}
{{end}}

{{define "unsafe.Pointer"}} 
    {{- "unsafe.Pointer" -}}
{{end}}
