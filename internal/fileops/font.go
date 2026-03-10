package fileops

import (
	"fmt"
	"os"
	"strings"
)

// LoadFont reads the font file and prepares it
func LoadFont(file string) ([]string, int) {

	// Read the font file
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("Error reading font file")
		os.Exit(1)
	}

	// ths split file into lines
	lines := strings.Split(string(data), "\n")

	// Standard ASCII art height
	height := 8

	return lines, height
}