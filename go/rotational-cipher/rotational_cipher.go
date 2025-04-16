package rotationalcipher

import (
	"regexp"
	"strings"
)

func isLetter(r rune) bool {
	letterRegex := regexp.MustCompile(`^\p{L}$`)

	return letterRegex.MatchString(string(r))
}

func RotationalCipher(plain string, shiftKey int) string {

	res := make([]rune, len(plain))

	for idx, char := range plain {
		if isLetter(char) {

			if string(char) == strings.ToLower(string(char)) {
				res[idx] = rune((int(char)-97+shiftKey)%26 + 97)
			}

			if string(char) == strings.ToUpper(string(char)) {
				res[idx] = rune((int(char)-65+shiftKey)%26 + 65)
			}
		} else {
			res[idx] = char
		}
	}

	return string(res)
}
