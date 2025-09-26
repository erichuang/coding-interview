/*
Reverse Integer - Mathematical Problem with Overflow Detection

Problem: Reverse digits of a 32-bit signed integer, return 0 if overflow occurs.

Key challenges:
1. Handle negative numbers correctly
2. Detect overflow before it happens
3. Don't use 64-bit integers

Time Complexity: O(log x) - Number of digits
Space Complexity: O(1) - Constant extra space
*/

package main

import (
	"fmt"
	"math"
	"strconv"
)

// reverseInteger reverses integer with overflow detection
func reverseInteger(x int) int {
	const (
		INT_MAX = math.MaxInt32 // 2147483647
		INT_MIN = math.MinInt32 // -2147483648
	)

	result := 0
	sign := 1
	if x < 0 {
		sign = -1
		x = -x
	}

	for x != 0 {
		digit := x % 10
		x /= 10

		// Check for overflow before adding the digit
		if result > (INT_MAX-digit)/10 {
			return 0
		}

		result = result*10 + digit
	}

	result *= sign

	// Final bounds check
	if result < INT_MIN || result > INT_MAX {
		return 0
	}

	return result
}

// reverseIntegerAlternative with explicit overflow checking
func reverseIntegerAlternative(x int) int {
	const (
		INT_MAX = math.MaxInt32
		INT_MIN = math.MinInt32
	)

	result := 0

	for x != 0 {
		var digit int
		if x > 0 {
			digit = x % 10
			x /= 10
		} else {
			// Handle negative numbers carefully
			digit = -((-x) % 10)
			x = -((-x) / 10)
		}

		// Check overflow before multiplication
		if result > INT_MAX/10 || (result == INT_MAX/10 && digit > INT_MAX%10) {
			return 0
		}
		if result < INT_MIN/10 || (result == INT_MIN/10 && digit < INT_MIN%10) {
			return 0
		}

		result = result*10 + digit
	}

	return result
}

// reverseIntegerString string-based approach for comparison
func reverseIntegerString(x int) int {
	const (
		INT_MAX = math.MaxInt32
		INT_MIN = math.MinInt32
	)

	sign := 1
	if x < 0 {
		sign = -1
		x = -x
	}

	// Reverse string representation
	s := strconv.Itoa(x)
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	// Convert back to integer
	reversed, _ := strconv.Atoi(string(runes))
	result := sign * reversed

	if result < INT_MIN || result > INT_MAX {
		return 0
	}

	return result
}

// Test cases
func testReverseInteger() {
	testCases := []struct {
		input    int
		expected int
	}{
		{123, 321},
		{-123, -321},
		{120, 21},
		{0, 0},
		{1534236469, 0},  // Overflow case
		{-2147483648, 0}, // Overflow case when reversed
		{1463847412, 2147483641},
		{-1463847412, -2147483641},
		{7, 7},
		{-7, -7},
		{1000, 1},
		{-1000, -1},
	}

	functions := map[string]func(int) int{
		"Main Method":   reverseInteger,
		"Alternative":   reverseIntegerAlternative,
		"String Method": reverseIntegerString,
	}

	for _, tc := range testCases {
		fmt.Printf("Input: %d\n", tc.input)
		fmt.Printf("Expected: %d\n", tc.expected)

		allPass := true
		for name, fn := range functions {
			result := fn(tc.input)
			fmt.Printf("Got (%s): %d\n", name, result)
			if result != tc.expected {
				allPass = false
			}
		}

		fmt.Printf("Pass: %t\n\n", allPass)
	}
}

// demonstrateOverflowDetection shows overflow detection step by step
func demonstrateOverflowDetection() {
	fmt.Println("Overflow Detection Demonstration:")
	fmt.Println("==================================================")

	const INT_MAX = math.MaxInt32
	fmt.Printf("INT_MAX = %d\n", INT_MAX)
	fmt.Printf("INT_MAX / 10 = %d\n", INT_MAX/10)
	fmt.Printf("INT_MAX %% 10 = %d\n\n", INT_MAX%10)

	// Example that would overflow
	x := 1534236469
	fmt.Printf("Reversing %d (would become 9646324351):\n", x)

	result := 0
	step := 1

	for x != 0 {
		digit := x % 10
		x /= 10

		fmt.Printf("Step %d: digit=%d, result=%d\n", step, digit, result)

		// Check overflow before adding digit
		if result > (INT_MAX-digit)/10 {
			fmt.Printf("  Overflow detected! %d > %d\n", result, (INT_MAX-digit)/10)
			fmt.Printf("  Would become: %d > %d\n", result*10+digit, INT_MAX)
			break
		}

		result = result*10 + digit
		fmt.Printf("  New result: %d\n", result)
		step++
	}

	fmt.Println()
}

func main() {
	demonstrateOverflowDetection()
	testReverseInteger()
}
