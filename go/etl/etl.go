package etl

import "strings"

func Transform(in map[int][]string) map[string]int {
	res := make(map[string]int, 0)

	for key, value := range in {
		for _, char := range value {
			res[strings.ToLower(char)] = key
		}
	}

	return res
}
