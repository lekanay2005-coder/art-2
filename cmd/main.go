package main

import (
	"os"

	"asciiart/internal/fileops"
)

func main() {

	// This check argument count or length of os.Args., 
	if len(os.Args) != 2 {
		return
	}

	// Get input text
	input := os.Args[1]

	// Convert literal \n to real newlines
	input = fileops.ConvertNewLines(input)

	// Load font file
	fontLines, height := fileops.LoadFont("standard.txt")

	// Print ASCII art
	fileops.PrintAscii(input, fontLines, height)
}