package translatable

type Translatable interface {
	Translate(key string, arguments any) (string, error)
	//Language() language.Tag
}
