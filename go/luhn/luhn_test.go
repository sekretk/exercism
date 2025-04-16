package luhn

import "testing"

func TestValid(t *testing.T) {
	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			if actual := Valid(tc.input); actual != tc.expected {
				t.Fatalf("Valid(%q) = %t, want: %t", tc.input, actual, tc.expected)
			}
		})
	}
}

func BenchmarkValid(b *testing.B) {
	if testing.Short() {
		b.Skip("skipping benchmark in short mode.")
	}
	for i := 0; i < b.N; i++ {
		for _, tc := range testCases {
			Valid(tc.input)
		}
	}
}

func TestIsShort(t *testing.T) {
	for _, tc := range testCases4IsShort {
		t.Run(tc.description, func(t *testing.T) {
			if actual := isShort(tc.input); actual != tc.expected {
				t.Fatalf("Valid(%q) = %t, want: %t", tc.input, actual, tc.expected)
			}
		})
	}
}

func TestOnlyDigits(t *testing.T) {
	for _, tc := range testCases4onlyDigits {
		t.Run(tc.description, func(t *testing.T) {
			if actual := onlyDigits(tc.input); actual != tc.expected {
				t.Fatalf("Valid(%q) = %t, want: %t", tc.input, actual, tc.expected)
			}
		})
	}
}

func TestRemoveSpaces(t *testing.T) {
	for _, tc := range testCases4removeSpaces {
		t.Run(tc.description, func(t *testing.T) {
			if actual := removeSpaces(tc.input); actual != tc.expected {
				t.Fatalf("Valid(%q) = %s, want: %s", tc.input, actual, tc.expected)
			}
		})
	}
}

func equalSlices[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestReverseGeneric(t *testing.T) {
	for _, tc := range testCases4reverseGeneric {
		t.Run(tc.description, func(t *testing.T) {
			if actual := reverseGeneric(tc.input); !equalSlices(actual, tc.expected) {
				t.Fatalf("reverseGeneric(%v) = %v, want: %v", tc.input, actual, tc.expected)
			}
		})
	}
}

func TestToNumsSlice(t *testing.T) {
	for _, tc := range testCases4toNumsSlice {
		t.Run(tc.description, func(t *testing.T) {
			actual, err := toNumsSlice(tc.input)
			if err == nil && tc.error {
				t.Fatalf("toNumsSlice(%v) = no error, expected error", tc.input)
			}

			if err != nil && !tc.error {
				t.Fatalf("toNumsSlice(%v) = error, expected NO error", tc.input)
			}

			if err != nil && !tc.error && !equalSlices(actual, tc.expected) {
				t.Fatalf("reverseGeneric(%v) = %v, want: %v", tc.input, actual, tc.expected)
			}
		})
	}
}

func TestCalcLuhn(t *testing.T) {
	for _, tc := range testCases4calcLuhn {
		t.Run(tc.description, func(t *testing.T) {
			if actual := calcLuhn(tc.input); actual != tc.expected {
				t.Fatalf("calcLuhn(%v) = %v, want: %v", tc.input, actual, tc.expected)
			}
		})
	}
}
