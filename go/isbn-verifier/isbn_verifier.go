package isbn

import (
	"regexp"
	"strconv"
)

func IsValidISBN(isbn string) bool {

	sum := 0
	len := 0

	for idx, char := range regexp.MustCompile(`-`).ReplaceAllString(isbn, "") {

		if idx >= 10 {
			return false
		}

		len++

		if idx == 9 && char == 'X' {
			sum += 10
			continue
		}

		if item, err := strconv.Atoi(string(char)); err == nil {
			sum += item * (10 - idx)
		} else {
			return false
		}
	}

	return len == 10 && sum%11 == 0
}
