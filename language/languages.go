package i18n_language

import "golang.org/x/text/language"

type Languages []language.Tag

func (t Languages) Find(lang language.Tag) language.Tag {
	//language.English
	for _, l := range t {
		if l == lang {
			return l
		}
	}

	if len(t) > 0 {
		return t[0]
	}

	return language.English

}
