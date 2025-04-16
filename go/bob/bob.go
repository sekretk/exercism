// This is a "stub" file.  It's a little start on your solution.
// It's not a complete solution though; you have to write some code.

// Package bob should have a package comment that summarizes what it's about.
// https://golang.org/doc/effective_go.html#commentary
package bob

import (
	"regexp"
)

// Hey should have a comment documenting it.
func Hey(remark string) string {
	remark = regexp.MustCompile(`^\s+|\s+$`).ReplaceAllString(remark, "")
	if remark == "" {
		return "Fine. Be that way!"
	}

	if regexp.MustCompile(`^[A-Z\s']+\?$`).MatchString(remark) {
		return "Calm down, I know what I'm doing!"
	}

	if regexp.MustCompile(`^[^a-z]*[A-Z][^a-z]*$`).MatchString(remark) {
		return "Whoa, chill out!"
	}

	if []rune(remark)[len([]rune(remark))-1] == '?' {
		return "Sure."
	}

	return "Whatever."
}
