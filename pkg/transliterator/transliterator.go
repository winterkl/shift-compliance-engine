package transliterator

import "github.com/alexsergivan/transliterator"

type Transliterator struct {
	service *transliterator.Transliterator
}

func New() *Transliterator {
	return &Transliterator{transliterator.NewTransliterator(nil)}
}

func (t Transliterator) Transliterate(text string) string {
	return t.service.Transliterate(text, "en")
}
