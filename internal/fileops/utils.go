package fileops

import "strings"

// convertNewLines converts "\n" into real newline characters
func ConvertNewLines(input string) string {
	return strings.ReplaceAll(input, "\\n", "\n")
}