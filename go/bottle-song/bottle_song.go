package bottlesong

import (
	"fmt"
	"unicode"
)

var numberToString = map[int]string{
	0:  "no",
	1:  "one",
	2:  "two",
	3:  "three",
	4:  "four",
	5:  "five",
	6:  "six",
	7:  "seven",
	8:  "eight",
	9:  "nine",
	10: "ten",
}

func capitalizeFirstChar(s string) string {
	if len(s) == 0 {
		return s // Return empty string if input is empty
	}

	// Convert the first rune to uppercase
	firstChar := unicode.ToUpper(rune(s[0]))

	// Combine the uppercase first character with the rest of the string
	return string(firstChar) + s[1:]
}

func pluralEnding(bottle int) string {
	if bottle == 1 {
		return ""
	}
	return "s"
}

func oneVerse(bottle int) []string {
	return []string{
		fmt.Sprintf("%s green bottle%s hanging on the wall,", capitalizeFirstChar(numberToString[bottle]), pluralEnding(bottle)),
		fmt.Sprintf("%s green bottle%s hanging on the wall,", capitalizeFirstChar(numberToString[bottle]), pluralEnding(bottle)),
		"And if one green bottle should accidentally fall,",
		fmt.Sprintf("There'll be %s green bottle%s hanging on the wall.", numberToString[bottle-1], pluralEnding(bottle-1)),
	}
}

func Recite(startBottles, takeDown int) []string {
	var res = []string{}

	for i := 0; i < takeDown; i++ {
		res = append(res, oneVerse(startBottles-i)...)
		if i+1 != takeDown {
			res = append(res, "")
		}
	}

	return res
}
