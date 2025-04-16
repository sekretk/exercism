package logs

import "unicode/utf8"

func getApp(char rune) string {
	switch char {
	case '❗':
		return "recommendation"
	case '🔍':
		return "search"
	case '☀':
		return "weather"
	default:
		return "default"
	}
}

// Application identifies the application emitting the given log.
func Application(log string) string {
	for _, char := range log {
		var app = getApp(char)
		if app != "default" {
			return app
		}
	}
	return "default"
}

// Replace replaces all occurrences of old with new, returning the modified log
// to the caller.
func Replace(log string, oldRune, newRune rune) string {
	var result = []rune(log)

	for i := 0; i < len(result); i++ {
		if result[i] == oldRune {
			result[i] = newRune
		}
	}

	return string(result)
}

// WithinLimit determines whether or not the number of characters in log is
// within the limit.
func WithinLimit(log string, limit int) bool {
	return utf8.RuneCountInString(log) <= limit
}
