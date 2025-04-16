package raindrops

import (
	"sort"
	"strconv"
)

func Convert(number int) string {

	dic := map[int]string{
		3: "Pling",
		5: "Plang",
		7: "Plong",
	}

	res := ""

	keys := make([]int, 0, len(dic))
	for key := range dic {
		keys = append(keys, key)
	}

	sort.Ints(keys)

	for _, key := range keys {
		if number%key == 0 {
			res += dic[key]
		}
	}

	// panic("Please implement the Convert function")

	if res == "" {
		return strconv.Itoa(number)
	}

	return res

}
