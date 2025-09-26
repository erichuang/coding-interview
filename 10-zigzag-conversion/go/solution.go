package main

import (
	"fmt"
	"strings"
)

// convert converts string to zigzag pattern and reads line by line.
// Time Complexity: O(n)
// Space Complexity: O(n)
func convert(s string, numRows int) string {
	if numRows == 1 || numRows >= len(s) {
		return s
	}

	// Create rows to store characters
	rows := make([]strings.Builder, numRows)
	currentRow := 0
	goingDown := false

	for _, char := range s {
		rows[currentRow].WriteRune(char)

		// Change direction when we hit top or bottom
		if currentRow == 0 || currentRow == numRows-1 {
			goingDown = !goingDown
		}

		// Move to next row
		if goingDown {
			currentRow++
		} else {
			currentRow--
		}
	}

	// Concatenate all rows
	var result strings.Builder
	for _, row := range rows {
		result.WriteString(row.String())
	}

	return result.String()
}

func main() {
	// Test cases
	testCases := []struct {
		s        string
		numRows  int
		expected string
	}{
		{"PAYPALISHIRING", 3, "PAHNAPLSIIGYIR"},
		{"PAYPALISHIRING", 4, "PINALSIGYAHRPI"},
		{"A", 1, "A"},
		{"ABCD", 2, "ACBD"},
	}

	for i, tc := range testCases {
		result := convert(tc.s, tc.numRows)
		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %s, got %s\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
