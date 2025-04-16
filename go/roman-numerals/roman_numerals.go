package romannumerals

import (
	"errors"
	"strings"
)

var romanNumerals = map[int]map[int]string{
	0: {
		1: "I",
		5: "V",
	},
	1: {
		1: "X",
		5: "L",
	},
	2: {
		1: "C",
		5: "D",
	},
	3: {
		1: "M",
	},
}

func repeatString(s string, n int) string {
	var builder strings.Builder
	for i := 0; i < n; i++ {
		builder.WriteString(s)
	}
	return builder.String()
}

func ToRomanNumeral(input int) (string, error) {
	if input <= 0 || input > 3_999 {
		return "", errors.New("error")
	}

	digits := make([]int, 0)

	for input > 0 {

		digits = append(digits, input%10)

		input = input / 10
	}

	res := ""

	for idx, digit := range digits {
		switch {
		case digit == 0:
			continue
		case digit <= 3:
			res = repeatString(romanNumerals[idx][1], digit) + res
			continue
		case digit == 4:
			res = romanNumerals[idx][1] + romanNumerals[idx][5] + res
			continue
		case digit == 5:
			res = romanNumerals[idx][5] + res
			continue
		case digit <= 8:
			res = romanNumerals[idx][5] + repeatString(romanNumerals[idx][1], digit-5) + res
			continue
		case digit <= 9:
			res = romanNumerals[idx][1] + romanNumerals[idx+1][1] + res
			continue
		}
	}

	return res, nil
}
