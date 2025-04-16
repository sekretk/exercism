package luhn

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func isShort(id string) bool {
	return len([]rune(id)) <= 1
}

func removeSpaces(str string) string {
	return strings.ReplaceAll(str, " ", "")
}

func onlyDigits(str string) bool {
	re := regexp.MustCompile(`^[0-9]+$`)
	return re.MatchString(str)
}

func reverseGeneric[T any](s []T) []T {
	reversed := make([]T, len(s))
	for i := 0; i < len(s); i++ {
		reversed[i] = s[len(s)-1-i]
	}
	return reversed
}

func toNumsSlice(str string) ([]int, error) {

	if !onlyDigits(str) {
		return nil, errors.New("not only digits in string")
	}
	nums := []int{}

	for _, char := range str {
		digit, err := strconv.Atoi(string(char))

		if err != nil {
			return nil, fmt.Errorf("invalid digit: %c", char)

		} else {
			nums = append(nums, digit)

		}
	}

	return nums, nil
}

func calcLuhn(nums []int) int {
	return 0
}

func Valid(id string) bool {

	noSpaces := removeSpaces(id)

	if isShort(noSpaces) {
		return false
	}

	var nums, err = toNumsSlice(noSpaces)

	if err != nil {
		return false
	}

	sum := 0

	for idx, num := range reverseGeneric(nums) {
		if idx%2 == 1 {
			dbl := (2 * num)

			if dbl > 9 {
				sum += (dbl - 9)
			} else {
				sum += dbl
			}
		} else {
			sum += num

		}
	}

	return sum%10 == 0
}
