package main

import (
	"strings"
	"testing"
)

// Mock font file lines for testing (simplified)
var mockFont = []string{
	" _ ", "| |", "|_|", "   ", // space
	" _ ", "| |", "|_|", "   ", // H
	" _ ", "| |", "|_|", "   ", // e
	" _ ", "| |", "|_|", "   ", // l
	" _ ", "| |", "|_|", "   ", // l
	" _ ", "| |", "|_|", "   ", // o
}

// Mock ASCII Art generator
func AsciiArtTest(input string, fontLines []string, fontHeight int) string {

	// convert literal \n into real newline
	input = strings.ReplaceAll(input, `\n`, "\n")

	// remove trailing newline to avoid double empty split
	input = strings.TrimRight(input, "\n")

	lines := strings.Split(input, "\n")

	result := ""

	for _, line := range lines {

		// handle empty line
		if line == "" {
			for i := 0; i < fontHeight; i++ {
				result += "\n"
			}
			continue
		}

		// build ascii art line
		for i := 0; i < fontHeight; i++ {
			for range line {
				result += fontLines[i]
			}
			result += "\n"
		}
	}

	return result
}

func TestAsciiArt(t *testing.T) {

	tests := []struct {
		name      string
		input     string
		wantLines int
	}{
		{"Single line", "Hello", 4},
		{"Two lines", "Hello\nThere", 8},
		{"Empty line", "\n", 4},
		{"Multi-line with empty", "Hello\n\nThere", 12},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got := AsciiArtTest(tt.input, mockFont, 4)

			gotLineCount := strings.Count(got, "\n")

			if gotLineCount != tt.wantLines {
				t.Errorf("AsciiArtTest() = %d lines, want %d", gotLineCount, tt.wantLines)
			}

		})
	}
}