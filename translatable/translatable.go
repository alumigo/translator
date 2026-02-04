package translatable

type Translatable interface {
	Translate(arguments any) (string, error)
}

type TranslatableT[Arg any] interface {
	Translatable
	ComposeTranslatableT[Arg]
}

type ComposeTranslatableT[Arg any] interface {
	TranslateT(arguments Arg) (string, error)
}
