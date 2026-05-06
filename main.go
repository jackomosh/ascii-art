package main

import (
	"fmt"
	"os"
	"strings"
)

// getBanner reads the template and normalizes line endings
func getBanner(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	content := strings.ReplaceAll(string(data), "\r\n", "\n")  // returns a string 
	return strings.Split(content, "\n"), nil
}

func main() {
	// 1. Basic argument check
	if len(os.Args) < 2 {
		return
	}

	rawInput := os.Args[1]
	if rawInput == "" {
		return
	}

	// 2. Handle literal backslash-n sequences from shell input
	input := strings.ReplaceAll(rawInput, "\\n", "\n")

	// 3. Special Case: Check if input consists ONLY of newlines
	// This handles inputs like "\n" or "\n\n" specifically
	onlyNewlines := true
	for _, char := range input {
		if char != '\n' {
			onlyNewlines = false
			break
		}
	}

	if onlyNewlines {
		for i := 0; i < len(input); i++ {
			fmt.Println()
		}
		return
	}
}