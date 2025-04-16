package isogram

import (
	"strings"
)

var separators = " -"

func IsIsogram(word string) bool {

	for idx, char := range strings.ToLower(word) {

		if strings.ContainsRune(separators, char) {
			continue
		}

		if strings.ContainsRune(strings.ToLower(word)[:idx], char) {
			return false
		}
	}

	return true
}
