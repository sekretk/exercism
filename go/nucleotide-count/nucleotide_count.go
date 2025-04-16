package dna

import "errors"

// Histogram is a mapping from nucleotide to its count in given DNA.
// Choose a suitable data type.
type Histogram map[rune]int

// DNA is a list of nucleotides. Choose a suitable data type.
type DNA string

var NUCS = []rune{'A', 'C', 'G', 'T'}

func Contains[T comparable](slice []T, item T) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// Counts generates a histogram of valid nucleotides in the given DNA.
// Returns an error if d contains an invalid nucleotide.
// /
// Counts is a method on the DNA type. A method is a function with a special receiver argument.
// The receiver appears in its own argument list between the func keyword and the method name.
// Here, the Counts method has a receiver of type DNA named d.
func (d DNA) Counts() (Histogram, error) {
	var h Histogram = make(Histogram)

	for _, nuc := range NUCS {
		h[nuc] = 0
	}

	for _, char := range d {
		if Contains(NUCS, char) {
			h[char] = h[char] + 1
		} else {
			return nil, errors.New("not a nucleotide")
		}
	}

	return h, nil
}
