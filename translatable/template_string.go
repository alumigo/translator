package translatable

//
//import (
//	"golang.org/x/text/language"
//	"text/template"
//)
//
//func NewTemplateString[Key ~string](
//	lang language.Tag,
//	templates map[Key]string,
//	templateFunctions template.FuncMap,
//	onExecuteError func(err error),
//) (*Template, error) {
//
//	result := make(map[Key]*template.Template, len(templates))
//
//	var err error
//	for k, v := range templates {
//
//		tpl := template.New(string(k))
//		tpl = tpl.Funcs(templateFunctions)
//		tpl, err = tpl.Parse(v)
//		if err != nil {
//			return nil, err
//		}
//
//		result[k] = tpl
//	}
//
//	return nil, nil
//	//return NewTemplate[Key](lang, result, onExecuteError), nil
//}
