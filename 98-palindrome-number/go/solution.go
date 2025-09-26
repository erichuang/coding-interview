/*
Palindrome Number - Mathematical Problem

Problem: Determine if an integer is a palindrome without converting to string.

Multiple approaches:
1. String conversion (simple but uses extra space)
2. Full mathematical reversal
3. Half reversal (optimal)

Time Complexity: O(log n) - Number of digits
Space Complexity: O(1) - Mathematical approaches use constant space
*/

package main

import (
	"fmt"
	"strconv"
)

// isPalindromeString checks palindrome using string conversion
func isPalindromeString(x int) bool {
	s := strconv.Itoa(x)
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}

// isPalindromeFullReverse checks by fully reversing the number
func isPalindromeFullReverse(x int) bool {
	// Negative numbers are not palindromes
	if x < 0 {
		return false
	}

	original := x
	reversedNum := 0

	for x > 0 {
		reversedNum = reversedNum*10 + x%10
		x /= 10
	}

	return original == reversedNum
}

// isPalindromeHalfReverse optimal approach - only reverse half
func isPalindromeHalfReverse(x int) bool {
	// Special cases
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	reversedHalf := 0
	for x > reversedHalf {
		reversedHalf = reversedHalf*10 + x%10
		x /= 10
	}

	// For even digits: x == reversedHalf
	// For odd digits: x == reversedHalf/10
	return x == reversedHalf || x == reversedHalf/10
}

// isPalindromeRecursive recursive approach for educational purposes
func isPalindromeRecursive(x int) bool {
	if x < 0 {
		return false
	}

	getDigits := func(num int) int {
		if num == 0 {
			return 1
		}
		count := 0
		for num > 0 {
			count++
			num /= 10
		}
		return count
	}

	power := func(base, exp int) int {
		result := 1
		for i := 0; i < exp; i++ {
			result *= base
		}
		return result
	}

	var checkPalindrome func(int, int) bool
	checkPalindrome = func(num, digits int) bool {
		if digits <= 1 {
			return true
		}

		// Get first and last digits
		firstDigit := num / power(10, digits-1)
		lastDigit := num % 10

		if firstDigit != lastDigit {
			return false
		}

		// Remove first and last digits
		middle := (num % power(10, digits-1)) / 10
		return checkPalindrome(middle, digits-2)
	}

	if x == 0 {
		return true
	}

	digitCount := getDigits(x)
	return checkPalindrome(x, digitCount)
}

// Test cases
func testIsPalindrome() {
	testCases := []struct {
		input    int
		expected bool
	}{
		{121, true},
		{-121, false},
		{10, false},
		{0, true},
		{1, true},
		{11, true},
		{12321, true},
		{12345, false},
		{1001, true},
		{1000021, false},
		{2147447412, true},
		{-1, false},
	}

	functions := map[string]func(int) bool{
		"String":       isPalindromeString,
		"Full Reverse": isPalindromeFullReverse,
		"Half Reverse": isPalindromeHalfReverse,
		"Recursive":    isPalindromeRecursive,
	}

	for _, tc := range testCases {
		fmt.Printf("Input: %d\n", tc.input)
		fmt.Printf("Expected: %t\n", tc.expected)

		allPass := true
		for name, fn := range functions {
			result := fn(tc.input)
			fmt.Printf("Got (%s): %t\n", name, result)
			if result != tc.expected {
				allPass = false
			}
		}

		fmt.Printf("Pass: %t\n\n", allPass)
	}
}

// demonstrateHalfReverse shows the half reverse algorithm step by step
func demonstrateHalfReverse() {
	fmt.Println("Half Reverse Algorithm Demonstration:")
	fmt.Println("====================================================")

	examples := []int{12321, 1221, 123}

	for _, x := range examples {
		fmt.Printf("Checking %d:\n", x)
		originalX := x
		reversedHalf := 0
		step := 1

		for x > reversedHalf {
			fmt.Printf("  Step %d: x=%d, reversedHalf=%d\n", step, x, reversedHalf)
			reversedHalf = reversedHalf*10 + x%10
			x /= 10
			step++
		}

		fmt.Printf("  Final: x=%d, reversedHalf=%d\n", x, reversedHalf)

		// Check both even and odd digit cases
		isPalindrome := x == reversedHalf || x == reversedHalf/10
		fmt.Printf("  Is palindrome: %t\n", isPalindrome)

		switch x {
		case reversedHalf:
			fmt.Printf("  Even digits: %d -> %d == %d\n", originalX, x, reversedHalf)
		case reversedHalf / 10:
			fmt.Printf("  Odd digits: %d -> %d == %d\n", originalX, x, reversedHalf/10)
		}

		fmt.Println()
	}
}

func main() {
	demonstrateHalfReverse()
	testIsPalindrome()
}
