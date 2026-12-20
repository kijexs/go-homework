package usecase

import (
	"strings"
	"unicode"

	"github.com/kljensen/snowball"
)

func tokenize(query string) []string {
	if query == "" {
		return nil
	}

	isNonLetter := func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}

	array := strings.FieldsFunc(query, isNonLetter)

	for i, word := range array {
		language := "english"

        if strings.ContainsFunc(word, func(r rune) bool {
            return unicode.Is(unicode.Cyrillic, r)
        }) {
            language = "russian"
        }

        stemmed, err := snowball.Stem(word, language, true)
        if err == nil {
            array[i] = stemmed
        }
	}

	return array
}
