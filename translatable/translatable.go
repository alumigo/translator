package translatable

type Translatable interface {
	Translate(key any, arguments any) (string, error)
}

type TranslatableT[Id any, Arg any] interface {
	Translatable
	ComposeTranslatableT[Id, Arg]
}

type ComposeTranslatableT[Id any, Arg any] interface {
	TranslateT(key Id, arguments Arg) (string, error)
}
