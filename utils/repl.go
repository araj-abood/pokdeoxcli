package utils

import (
	"regexp"
	"strings"
)

func CleanInput(text string) []string {
	// Sanatize the string
	trimmedString := strings.TrimSpace(text)

	reg := regexp.MustCompile(`\s\s+`)
	replace := " "
	removedExtraSpaces := reg.ReplaceAllString(trimmedString, replace)

	if len(removedExtraSpaces) == 0 {
		return []string{}
	}

	return strings.Split(strings.ToLower(removedExtraSpaces), " ")
}
