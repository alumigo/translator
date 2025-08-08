package i18n2

import "golang.org/x/text/language"

type I18n interface {
	Translate(key string, arguments any) string
	Language() language.Tag
}
