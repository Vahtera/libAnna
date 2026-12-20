package libAnna

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ANSI color constants (matching your Python colors.py)
const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
)

// OpenFile reads a UTF-8 file line-by-line into a trimmed slice of strings.
func OpenFile(fileName string) ([]string, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

// ClearScreen clears the terminal using ANSI escape codes.
func ClearScreen() {
	fmt.Print("\033[H\033[2J")
}
