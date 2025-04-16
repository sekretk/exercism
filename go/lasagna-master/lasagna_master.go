package lasagna

// TODO: define the 'PreparationTime()' function
func PreparationTime(slice []string, avgPrepTime int) int {
	if avgPrepTime == 0 {
		return len(slice) * 2
	} else {
		return len(slice) * avgPrepTime
	}
}

// TODO: define the 'Quantities()' function
func Quantities(slice []string) (int, float64) {
	var noodles, sauce int

	for _, item := range slice {
		if item == "noodles" {
			noodles++
		}
		if item == "sauce" {
			sauce++
		}
	}

	return noodles * 50, float64(sauce) * 0.2
}

// TODO: define the 'AddSecretIngredient()' function
func AddSecretIngredient(secrets []string, slice []string) {
	slice = append((slice)[:len(slice)-1], secrets[len(secrets)-1])
}

// TODO: define the 'ScaleRecipe()' function
func ScaleRecipe(quantities []float64, portions int) []float64 {
	var result = make([]float64, len(quantities))
	for idx, item := range quantities {
		result[idx] = item * float64(portions) / 2
	}

	return result
}

// Your first steps could be to read through the tasks, and create
// these functions with their correct parameter lists and return types.
// The function body only needs to contain `panic("")`.
//
// This will make the tests compile, but they will fail.
// You can then implement the function logic one by one and see
// an increasing number of tests passing as you implement more
// functionality.
