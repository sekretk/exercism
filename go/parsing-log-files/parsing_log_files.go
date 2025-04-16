package parsinglogfiles

import "regexp"

func IsValidLine(text string) bool {
	// panic("Please implement the IsValidLine function")
	re := regexp.MustCompile(`^\[(TRC|DBG|INF|WRN|ERR|FTL)\]`)
	return re.MatchString(text)
}

func SplitLogLine(text string) []string {
	// panic("Please implement the SplitLogLine function")
	re := regexp.MustCompile(`<(\~|\*|\=|\-|)+>`)
	return re.Split(text, -1)
}

func CountQuotedPasswords(lines []string) int {
	// panic("Please implement the CountQuotedPasswords function")
	var res int

	re := regexp.MustCompile(`(?i)".*password.*"`)

	for _, line := range lines {
		if re.MatchString(line) {
			res++
		}
	}

	return res
}

func RemoveEndOfLineText(text string) string {
	// panic("Please implement the RemoveEndOfLineText function")
	re := regexp.MustCompile(`end-of-line\d+`)

	return re.ReplaceAllString(text, "")
}

func TagWithUserName(lines []string) []string {
	// panic("Please implement the TagWithUserName function")
	var res []string = lines

	re := regexp.MustCompile(`User\s+\w+`)

	for idx, line := range lines {
		if re.MatchString(line) {
			var withUser = re.FindString(line)
			reUser := regexp.MustCompile(`User\s+`)
			res[idx] = "[USR] " + reUser.ReplaceAllString(withUser, "") + " " + line
		}
	}

	return res
}
