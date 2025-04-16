package hamming

import "errors"

func Distance(a, b string) (int, error) {

	if len(a) != len(b) {
		return 0, errors.New("should be equal length")
	}
	result := 0
	runes := []rune(b)
	for index, char := range a {
		if char != runes[index] {
			result = result + 1
		}
	}

	return result, nil
}
