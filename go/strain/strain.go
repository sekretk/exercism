package strain

func Keep[T any](slice []T, fn func(T) bool) []T {
	res := make([]T, 0)
	for _, v := range slice {
		if fn(v) {
			res = append(res, v)
		}
	}
	return res
}

func Discard[T any](slice []T, fn func(T) bool) []T {
	res := make([]T, 0)
	for _, v := range slice {
		if !fn(v) {
			res = append(res, v)
		}
	}
	return res
}
