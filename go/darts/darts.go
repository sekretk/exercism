package darts

import "math"

func Score(x, y float64) int {
	len := math.Sqrt(x*x + y*y)

	switch {
	case (len > 10):
		return 0
	case len > 5:
		return 1
	case len > 1:
		return 5
	default:
		return 10
	}
}
