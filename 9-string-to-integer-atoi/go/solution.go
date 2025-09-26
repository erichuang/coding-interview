package main

import (
	"fmt"
	"math"
)

// myAtoi converts string to 32-bit signed integer.
// Time Complexity: O(n)
// Space Complexity: O(1)
func myAtoi(s string) int {
	const (
		INT_MAX = math.MaxInt32
		INT_MIN = math.MinInt32
	)

	// Step 1: Skip leading whitespace
	i := 0
	for i < len(s) && s[i] == ' ' {
		i++
	}

	if i == len(s) {
		return 0
	}

	// Step 2: Check sign
	sign := 1
	if s[i] == '-' {
		sign = -1
		i++
	} else if s[i] == '+' {
		i++
	}

	// Step 3: Read digits and build number
	result := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		digit := int(s[i] - '0')

		// Check for overflow before adding digit
		if result > (INT_MAX-digit)/10 {
			if sign == 1 {
				return INT_MAX
			}
			return INT_MIN
		}

		result = result*10 + digit
		i++
	}

	return sign * result
}

func main() {
	// Test cases
	testCases := []struct {
		input    string
		expected int
	}{
		{"42", 42},
		{"   -42", -42},
		{"4193 with words", 4193},
		{"words and 987", 0},
		{"-91283472332", math.MinInt32},
		{"91283472332", math.MaxInt32},
		{"", 0},
		{"   ", 0},
		{"+1", 1},
	}

	for i, tc := range testCases {
		result := myAtoi(tc.input)
		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %d, got %d\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
