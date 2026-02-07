package utils

import (
	"fmt"
	"regexp"
	"strings"
)

func CleanInput(text string) []string {
	// Sanatize the string
	trimmedString := strings.TrimSpace(text)

	reg := regexp.MustCompile(`\s\s+`)
	replace := " "
	fmt.Println(trimmedString)
	removedExtraSpaces := reg.ReplaceAllString(trimmedString, replace)
	fmt.Println(removedExtraSpaces)

	if len(removedExtraSpaces) == 0 {
		return []string{}
	}

	return strings.Split(removedExtraSpaces, " ")
}
