package thefarm

import (
	"errors"
	"fmt"
)

// TODO: define the 'DivideFood' function
func DivideFood(calc FodderCalculator, numCow int) (float64, error) {
	var am, error = calc.FodderAmount(numCow)

	if error != nil {
		return 0, error
	}

	var fact, errorFactor = calc.FatteningFactor()

	if errorFactor != nil {
		return 0, errorFactor
	}

	return am * fact / float64(numCow), nil
}

// TODO: define the 'ValidateInputAndDivideFood' function
func ValidateInputAndDivideFood(calc FodderCalculator, numCow int) (float64, error) {
	if numCow > 0 {
		return DivideFood(calc, numCow)
	}

	return 0, errors.New("invalid number of cows")
}

type InvalidCowsError struct {
	message string
}

func (e *InvalidCowsError) Error() string {
	return e.message
}

// TODO: define the 'ValidateNumberOfCows' function
func ValidateNumberOfCows(count int) *InvalidCowsError {
	if count < 0 {
		return &InvalidCowsError{
			message: fmt.Sprintf("%d cows are invalid: there are no negative cows", count),
		}
	}

	if count == 0 {
		return &InvalidCowsError{
			message: fmt.Sprintf("%d cows are invalid: no cows don't need food", count),
		}
	}

	return nil
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
