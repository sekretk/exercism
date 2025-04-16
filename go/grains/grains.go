package grains

import "errors"

func Square(number int) (uint64, error) {
	if number <= 0 || number > 64 {
		return 0, errors.New("error")
	}

	if number == 1 {
		return 1, nil
	}

	if res, err := Square((number - 1)); err == nil {
		return res * 2, nil
	} else {
		return 0, err
	}
}

func Square2(number int) (cell uint64, sum uint64) {

	if number == 1 {
		return 1, 1
	}

	prevCell, total := Square2(number - 1)

	return prevCell * 2, total + prevCell*2

}

func Total() uint64 {
	_, total := Square2(64)
	return total
}
