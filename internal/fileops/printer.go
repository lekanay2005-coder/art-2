package fileops

import (
	"fmt"
	"strings"
)

// printAscii prints the ASCII art
func PrintAscii(input string, font []string, height int) {

	// Split input into lines
	inputLines := strings.Split(input, "\n")

	// Loop through each input line
	for _, line := range inputLines {

		// If the line is empty print a blank line
		if line == "" {
			fmt.Println()
			continue
		}

		// Print each row of ASCII art
		for i := 0; i < height; i++ {

			// Loop through each character
			for _, char := range line {

				// Skip unsupported characters
				if char < 32 || char > 126 {
					continue
				}

				// Find the correct position in the font file
				index := int(char-32)*(height+1) + i

				// Print that row
				fmt.Print(font[index])
			}

			// Move to next line after each row
			fmt.Println()
		}
	}
}