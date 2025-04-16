package diffsquares

func squareInt(n int) int {
	return n * n
}

func SquareOfSum(n int) int {
	return squareInt((n + 1) * n / 2)
}

func SumOfSquares(n int) int {
	res := 0
	for i := 1; i <= n; i++ {
		res += squareInt(i)
	}
	return res
}

func Difference(n int) int {
	return SquareOfSum(n) - SumOfSquares(n)
}
