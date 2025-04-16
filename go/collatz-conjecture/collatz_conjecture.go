package collatzconjecture

import "errors"

func CollatzConjecture(n int) (int, error) {
	// panic("Please implement the CollatzConjecture function")

	if n <= 0 {
		return 0, errors.New("sgould be positive")
	}

	if n == 1 {
		return 0, nil
	}

	if n%2 == 0 {
		var cnt, _ = CollatzConjecture(int(n / 2))

		return cnt + 1, nil
	}

	var cnt, _ = CollatzConjecture(n*3 + 1)

	return cnt + 1, nil
}
