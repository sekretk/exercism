package reverse

func ReverseAny[T any](input []T) []T {
	res := make([]T, len(input))

	for i := range input {
		res[len(input)-i-1] = input[i]
	}

	return res
}

func Reverse(input string) string {
	return string(ReverseAny([]rune(input)))
}
