package translatable

//
//import (
//	"golang.org/x/text/language"
//	"text/template"
//)
//
//func NewTemplateString[GetKey ~string](
//	lang language.Tag,
//	templates map[GetKey]string,
//	templateFunctions template.FuncMap,
//	onExecuteError func(err error),
//) (*Template, error) {
//
//	result := make(map[GetKey]*template.Template, len(templates))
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
//	//return NewTemplate[GetKey](lang, result, onExecuteError), nil
//}
