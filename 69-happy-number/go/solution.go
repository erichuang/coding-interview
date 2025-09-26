package main

import (
	"fmt"
)

// isHappy determines if a number is happy using hash set approach
func isHappy(n int) bool {
	// Helper function to calculate sum of squares of digits
	getSumOfSquares := func(num int) int {
		total := 0
		for num > 0 {
			digit := num % 10
			total += digit * digit
			num /= 10
		}
		return total
	}

	seen := make(map[int]bool)

	for n != 1 && !seen[n] {
		seen[n] = true
		n = getSumOfSquares(n)
	}

	return n == 1
}

// isHappyTwoPointers determines if a number is happy using Floyd's cycle detection
func isHappyTwoPointers(n int) bool {
	// Helper function to calculate sum of squares of digits
	getSumOfSquares := func(num int) int {
		total := 0
		for num > 0 {
			digit := num % 10
			total += digit * digit
			num /= 10
		}
		return total
	}

	slow := n
	fast := getSumOfSquares(n)

	// Floyd's cycle detection algorithm
	for fast != 1 && slow != fast {
		slow = getSumOfSquares(slow)
		fast = getSumOfSquares(getSumOfSquares(fast))
	}

	return fast == 1
}

func main() {
	testCases := []struct {
		n        int
		expected bool
	}{
		{19, true},
		{2, false},
		{1, true},
		{7, true},
		{10, true},
		{23, true},
		{4, false},
		{20, false},
		{82, true},  // From the 19 example sequence
		{68, false}, // From the 19 example sequence but will cycle
	}

	for i, tc := range testCases {
		result1 := isHappy(tc.n)
		result2 := isHappyTwoPointers(tc.n)

		status1 := "✓"
		if result1 != tc.expected {
			status1 = "✗"
		}

		status2 := "✓"
		if result2 != tc.expected {
			status2 = "✗"
		}

		fmt.Printf("Test %d: %s hash_set(%d) = %t\n", i+1, status1, tc.n, result1)
		fmt.Printf("         %s two_pointers(%d) = %t, expected %t\n", status2, tc.n, result2, tc.expected)
	}
}
