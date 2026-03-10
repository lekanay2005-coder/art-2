# ASCII Art (Go)

## Description

This project is a Go program that receives a string as an argument and
prints a **graphical ASCII art representation** of the string using
banner files such as:

-   standard.txt
-   shadow.txt
-   thinkertoy.txt

Each character in the banner files is represented using **8 lines of
ASCII graphics**.

The program reads the banner file and prints characters **side‑by‑side**
to form large text.

------------------------------------------------------------------------

## Features

-   Converts normal text into ASCII art
-   Supports letters, numbers, spaces, and special characters
-   Handles newline characters (`\n`)
-   Works correctly with `cat -e`
-   Prevents unsupported ASCII characters from crashing the program

------------------------------------------------------------------------

## Project Structure

    ascii-art/
cmd/main.go         // Program entry point
|── standard.txt
├── shadow.txt
└── thinkertoy.txt
internal/
fileops/
├── printer.go       // Handles ASCII printing
├── font.go          // Reads and prepares the font
└── utils.go       // Helper functions (newline handling etc.)
go.mod
ReadMe.md



------------------------------------------------------------------------

## How It Works

1.  The program reads the input argument from the terminal.
2.  It converts any `\n` into real newline characters.
3.  It reads the ASCII banner file (`standard.txt`).
4.  Each character is located using its ASCII value.
5.  The program prints characters **row by row** to build the ASCII art.

Each character occupies:

-   **8 rows**
-   **1 empty separator line**

So each character block takes **9 lines** in the banner file.

------------------------------------------------------------------------

## ASCII Range Supported

The program only supports ASCII characters from:

    32 (space) → 126 (~)

Characters outside this range are ignored to prevent errors.

------------------------------------------------------------------------

## Installation

Make sure you have **Go installed**.

Check with:

    go version

Clone or download the project folder.

------------------------------------------------------------------------

## Usage

Run the program using:

    go run . "Hello"

Example output:

 
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                

------------------------------------------------------------------------

## Using New Lines

You can create multiple lines using `\n`.

Example:

    go run . "Hello\nThere"

------------------------------------------------------------------------

## Using cat -e (for testing)

To show line endings clearly:

    go run . "Hello" | cat -e

Example output:

     _    _          _   _          $
    | |  | |        | | | |         $
    | |__| |   ___  | | | |   ___   $
    |  __  |  / _ \ | | | |  / _ \  $
    | |  | | |  __/ | | | | | (_) | $
    |_|  |_|  \___| |_| |_|  \___/  $
                                    $
                                    $

`$` represents the **end of each line**.

------------------------------------------------------------------------

## Example Commands

    go run . "Hello"
    go run . "Hello There"
    go run . "Hello\nThere"
    go run . "Hello\n\nThere"
    go run . "{Hello There}"
    go run . "1Hello 2There"

------------------------------------------------------------------------

## Error Handling

The program safely handles:

-   Unsupported characters
-   Missing font files
-   Incorrect arguments

------------------------------------------------------------------------

## Learning Goals

This project helps practice:

-   Go file system API (`os.ReadFile`)
-   String manipulation (`strings` package)
-   ASCII encoding
-   Command line arguments
-   Loop logic and indexing

------------------------------------------------------------------------

## Author

Olalekan Olatunbosun(oolatunbo)

## Co_Author.

ADEYEMI OLUSOLA  (aolusola)

OLAMILEKAN ADEBANJO  (oadebanjo)