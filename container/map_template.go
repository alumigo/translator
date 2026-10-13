package container

import (
	"github.com/alumigo/container"
	"github.com/alumigo/conversion"
	conversion2 "github.com/alumigo/i18n/conversion"
	template2 "github.com/alumigo/strings/template"
)

func NewMapTemplates[KeyParameter any](
	tmpl template2.Template,
	includeParent bool,
) *container.Map[string, conversion.Parameter[KeyParameter]] {

	maps := make(map[string]conversion.Parameter[KeyParameter])

	for _, v := range template2.Split(tmpl, includeParent) {

		maps[v.Name()] = conversion2.NewTemplate[KeyParameter](v)

	}

	return container.NewMap(maps)
}
