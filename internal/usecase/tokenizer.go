package usecase

import (
	"strings"
	"unicode"
)

func tokenize(query string) []string {
	if query == "" {
		return nil
	}

	isNonLetter := func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}

	query = strings.TrimSpace(query)
	query = strings.ToLower(query)
	array := strings.FieldsFunc(query, isNonLetter)

	return array
}
