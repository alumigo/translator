{{define "int"}} 
    {{- . -}}
{{end}}

{{define "int8"}} 
    {{- . -}}
{{end}}

{{define "int16"}} 
    {{- . -}}
{{end}}

{{define "int32"}} 
    {{- . -}}
{{end}}

{{define "int64"}} 
    {{- . -}}
{{end}}

{{define "uint"}} 
    {{- . -}}
{{end}}

{{define "uint8"}} 
    {{- . -}}
{{end}}

{{define "uint16"}} 
    {{- . -}}
{{end}}

{{define "uint32"}} 
    {{- . -}}
{{end}}

{{define "uint64"}} 
    {{- . -}}
{{end}}

{{define "uintptr"}} 
    {{- . -}}
{{end}}

{{define "float32"}} 
    {{- . -}}
{{end}}

{{define "float64"}} 
    {{- . -}}
{{end}}

{{define "complex64"}} 
    {{- . -}}
{{end}}

{{define "complex128"}} 
    {{- . -}}
{{end}}

{{define "string"}}  
    {{- stringTruncate . -}}
{{end}}

{{define "bool" -}}
    boolean {{  . -}}
{{end}}

{{define "invalid"}}   
    {{- "null" -}}
{{end}}

{{define "array"}}

    {{- $lastIndex := itemsMax -}}

    {{- type . -}}
    {{- "[" -}}

    {{- range $index, $value :=  . -}}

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

    {{- type . -}}

    ( {{- len . -}} )
    {{- "[" -}}

    {{- range $index, $value :=  . -}}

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

    {{- type . -}}

    ( {{- len . -}} )
    {{- "[" -}}

    {{- range $key, $value :=  . -}}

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
    {{- value (dereference .) -}}
{{end}}

{{define "unsafe.Pointer"}} 
    {{- "unsafe.Pointer" -}}
{{end}}
