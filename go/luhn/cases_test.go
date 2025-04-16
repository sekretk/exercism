package luhn

// This is an auto-generated file. Do not change it manually. Run the generator to update the file.
// See https://github.com/exercism/go#synchronizing-tests-and-instructions
// Source: exercism/problem-specifications
// Commit: fc7ad52 luhn: test-case covering the usage of %5==0 (#2056)

var testCases = []struct {
	description string
	input       string
	expected    bool
}{
	{
		description: "single digit strings can not be valid",
		input:       "1",
		expected:    false,
	},
	{
		description: "a single zero is invalid",
		input:       "0",
		expected:    false,
	},
	{
		description: "a simple valid SIN that remains valid if reversed",
		input:       "059",
		expected:    true,
	},
	{
		description: "a simple valid SIN that becomes invalid if reversed",
		input:       "59",
		expected:    true,
	},
	{
		description: "a valid Canadian SIN",
		input:       "055 444 285",
		expected:    true,
	},
	{
		description: "small sequence",
		input:       "59", //10-9+5=6
		expected:    true,
	},
	{
		description: "invalid Canadian SIN",
		input:       "055 444 286",
		//            015 848 276
		expected: false,
	},
	{
		description: "invalid credit card",
		input:       "8273 1232 7352 0569",
		expected:    false,
	},
	{
		description: "invalid long number with an even remainder",
		input:       "1 2345 6789 1234 5678 9012",
		expected:    false,
	},
	{
		description: "invalid long number with a remainder divisible by 5",
		input:       "1 2345 6789 1234 5678 9013",
		expected:    false,
	},
	{
		description: "valid number with an even number of digits",
		input:       "095 245 88",
		expected:    true,
	},
	{
		description: "valid number with an odd number of spaces",
		input:       "234 567 891 234",
		expected:    true,
	},
	{
		description: "valid strings with a non-digit added at the end become invalid",
		input:       "059a",
		expected:    false,
	},
	{
		description: "valid strings with punctuation included become invalid",
		input:       "055-444-285",
		expected:    false,
	},
	{
		description: "valid strings with symbols included become invalid",
		input:       "055# 444$ 285",
		expected:    false,
	},
	{
		description: "single zero with space is invalid",
		input:       " 0",
		expected:    false,
	},
	{
		description: "more than a single zero is valid",
		input:       "0000 0",
		expected:    true,
	},
	{
		description: "input digit 9 is correctly converted to output digit 9",
		input:       "091",
		expected:    true,
	},
	{
		description: "very long input is valid",
		input:       "9999999999 9999999999 9999999999 9999999999",
		expected:    true,
	},
	{
		description: "valid luhn with an odd number of digits and non zero first digit",
		input:       "109",
		expected:    true,
	},
	{
		description: "using ascii value for non-doubled non-digit isn't allowed",
		input:       "055b 444 285",
		expected:    false,
	},
	{
		description: "using ascii value for doubled non-digit isn't allowed",
		input:       ":9",
		expected:    false,
	},
	{
		description: "non-numeric, non-space char in the middle with a sum that's divisible by 10 isn't allowed",
		input:       "59%59",
		expected:    false,
	},
}

var testCases4IsShort = []struct {
	description string
	input       string
	expected    bool
}{
	{
		description: "empty string",
		input:       "",
		expected:    true,
	},
	{
		description: "single element",
		input:       "A",
		expected:    true,
	},
	{
		description: "two element",
		input:       "ab",
		expected:    false,
	},
	{
		description: "cyrilic",
		input:       "й",
		expected:    true,
	},
}

var testCases4removeSpaces = []struct {
	description string
	input       string
	expected    string
}{
	{
		description: "empty",
		input:       "",
		expected:    "",
	},
	{
		description: "space betwen numbers",
		input:       "1 2",
		expected:    "12",
	},
	{
		description: "space before numbers",
		input:       " 1234",
		expected:    "1234",
	},
	{
		description: "space after numbers",
		input:       "1234 ",
		expected:    "1234",
	},
	{
		description: "only spaces",
		input:       "     ",
		expected:    "",
	},
	{
		description: "spaces betwen letters",
		input:       "a b V g D ",
		expected:    "abVgD",
	},
}

var testCases4onlyDigits = []struct {
	description string
	input       string
	expected    bool
}{
	{
		description: "letters",
		input:       "aBcdE",
		expected:    false,
	},
	{
		description: "digits only",
		input:       "31415",
		expected:    true,
	},
	{
		description: "one digit",
		input:       "1",
		expected:    true,
	},
	{
		description: "digits and staffs",
		input:       "1 2  34 kostiya gopka",
		expected:    false,
	},
	{
		description: "empty",
		input:       "",
		expected:    false,
	},
	{
		description: "digits and space",
		input:       " 532 1",
		expected:    false,
	},
}

var testCases4reverseGeneric = []struct {
	description string
	input       []int
	expected    []int
}{
	{
		description: "empty",
		input:       []int{},
		expected:    []int{},
	},
	{
		description: "one",
		input:       []int{1},
		expected:    []int{1},
	},
	{
		description: "two",
		input:       []int{1, 2},
		expected:    []int{2, 1},
	},
	{
		description: "many",
		input:       []int{1, 2, 3, 4},
		expected:    []int{4, 3, 2, 1},
	},
	{
		description: "with repeats",
		input:       []int{1, 2, 2, 4},
		expected:    []int{4, 2, 2, 1},
	},
}

var testCases4toNumsSlice = []struct {
	description string
	input       string
	expected    []int
	error       bool
}{
	{
		description: "empty",
		input:       "",
		expected:    []int{},
		error:       true,
	},
	{
		description: "one letter",
		input:       "2",
		expected:    []int{2},
		error:       false,
	},
	{
		description: "two letters",
		input:       "23",
		expected:    []int{2, 3},
		error:       false,
	},
	{
		description: "two same letters",
		input:       "55",
		expected:    []int{5, 5},
		error:       false,
	},
	{
		description: "two letters with non-digits",
		input:       "2 3",
		expected:    []int{},
		error:       true,
	},
	{
		description: "multiple with leading zero",
		input:       "055444286",
		expected:    []int{0, 5, 5, 4, 4, 4, 2, 8, 6},
		error:       false,
	},
}

var testCases4calcLuhn = []struct {
	description string
	input       []int
	expected    int
}{
	{
		description: "empty",
		input:       []int{},
		expected:    0,
	},
	{
		description: "single",
		input:       []int{9},
		expected:    9,
	},
}
