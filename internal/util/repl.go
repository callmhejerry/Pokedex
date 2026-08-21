package util

import "strings"

func CleanInput(text string) []string {
	fields := strings.Fields(text)
	var cleanInput []string

	for _, field := range fields {
		cleanInput = append(cleanInput, strings.ToLower(field))
	}
	return cleanInput
}
