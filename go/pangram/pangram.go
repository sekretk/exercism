package pangram

import "strings"

func remove[T comparable](slice []T, item T) []T {

	for i := range slice {
		if slice[i] == item {
			return append(slice[:i], slice[i+1:]...)
		}
	}

	return slice
}

func IsPangram(input string) bool {
	var letters []rune

	for i := 'a'; i <= 'z'; i++ {
		letters = append(letters, i)
	}

	for _, char := range strings.ToLower(input) {
		letters = remove(letters, char)

		if len(letters) == 0 {
			return true
		}
	}

	return len(letters) == 0
}
