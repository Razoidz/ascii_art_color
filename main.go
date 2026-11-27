package main

import (
	"fmt"
	"os"
	"strings"
)

const charHeight = 8
const blockSize = 9
const asciiOffset = ' '

func main() {
	var colorFlag, subString, text string

	// ✅ Support BOTH modes (with or without substring)
	if len(os.Args) == 4 {
		colorFlag = os.Args[1]
		subString = os.Args[2]
		text = strings.ReplaceAll(os.Args[3], "\\n", "\n")
	} else if len(os.Args) == 3 {
		colorFlag = os.Args[1]
		subString = "" // unify behavior
		text = strings.ReplaceAll(os.Args[2], "\\n", "\n")
	} else {
		fmt.Println("Usage: go run . --color=<color> [substring] <text>")
		return
	}

	// prevents empty text
	if text == "" {
		fmt.Println("Error: no text provided")
		return
	}

	// safely splits --color=red
	parts := strings.SplitN(colorFlag, "=", 2)
	if len(parts) != 2 {
		fmt.Println("Error: invalid color flag")
		return
	}
	color := strings.ToLower(parts[1])

	var colorCode string
	switch color {
	case "black":
		colorCode = "\033[30m"
	case "red":
		colorCode = "\033[31m"
	case "green":
		colorCode = "\033[32m"
	case "yellow":
		colorCode = "\033[33m"
	case "blue":
		colorCode = "\033[34m"
	case "magenta":
		colorCode = "\033[35m"
	case "cyan":
		colorCode = "\033[36m"
	case "white":
		colorCode = "\033[37m"
	case "orange": // optional extended color
		colorCode = "\033[38;5;208m"
	default:
		fmt.Println("Error: invalid color")
		return
	}

	// Build mask before generating ASCII
	mask := buildMask(text, subString)

	// Read font file
	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("Error reading font file:", err)
		return
	}
	bannerLines := strings.Split(string(data), "\n")

	// Generate ASCII art
	result, err := asciiArt(text, bannerLines, mask, colorCode)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Print(result)
}

// Build mask to color substring letters
func buildMask(text string, subString string) []bool {
	mask := make([]bool, len(text))
	textLower := strings.ToLower(text)
	subStringLower := strings.ToLower(subString)

	// ✅ If no substring → color everything
	if subStringLower == "" {
		for i := range mask {
			mask[i] = true
		}
		return mask
	}

	// mark all occurrences of substring
	for i := 0; i <= len(text)-len(subStringLower); i++ {
		if textLower[i:i+len(subStringLower)] == subStringLower {
			for j := 0; j < len(subStringLower); j++ {
				mask[i+j] = true
			}
			i += len(subStringLower) - 1
		}
	}
	return mask
}

// Generate ASCII art with optional coloring per character
func asciiArt(text string, bannerLines []string, mask []bool, colorCode string) (string, error) {
	if text == "" {
		return "", nil
	}

	reset := "\033[0m"
	var result strings.Builder
	lines := strings.Split(text, "\n")
	previousWasEmpty := false

	for _, line := range lines {
		if line == "" {
			if !previousWasEmpty {
				result.WriteByte('\n')
				previousWasEmpty = true
			}
			continue
		}
		previousWasEmpty = false

		// ✅ Track input character index separately
		for row := 0; row < charHeight; row++ {
			for i, char := range line {
				// Validate character
				if char < ' ' || char > '~' {
					return "", fmt.Errorf("unsupported character: %q", char)
				}

				index := row + (int(char-asciiOffset) * blockSize) + 1
				if index >= len(bannerLines) {
					return "", fmt.Errorf("invalid font file")
				}

				// Apply mask per character
				if i < len(mask) && mask[i] {
					result.WriteString(colorCode + bannerLines[index] + reset)
				} else {
					result.WriteString(bannerLines[index])
				}
			}
			result.WriteByte('\n')
		}
	}

	return result.String(), nil
}
