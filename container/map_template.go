package container

//
//import (
//	"github.com/alumigo/container"
//	"github.com/alumigo/conversion"
//	template2 "github.com/alumigo/template"
//	conversion2 "github.com/alumigo/translator/conversion"
//)
//
//func NewMapTemplates[KeyParameter any](
//	tmpl template2.Template,
//	includeParent bool,
//) *container.Map[string, conversion.Conversion[KeyParameter, string]] {
//
//	maps := make(map[string]conversion.Conversion[KeyParameter, string])
//
//	for _, v := range template2.Split(tmpl, includeParent) {
//
//		maps[v.Name()] = conversion2.NewTemplate[KeyParameter](v)
//
//	}
//
//	return container.NewMap(maps)
//}
