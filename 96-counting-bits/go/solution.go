/*
Counting Bits - Dynamic Programming with Bit Manipulation

Problem: Generate array where ans[i] = number of 1 bits in binary of i.

Multiple DP approaches:
1. Using i & (i-1) relationship
2. Using right shift i >> 1 relationship  
3. Using offset pattern with powers of 2

Time Complexity: O(n) - Single pass with O(1) work per element
Space Complexity: O(1) - Excluding output array
*/

package main

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// countBitsKernighan uses Brian Kernighan's insight
func countBitsKernighan(n int) []int {
	dp := make([]int, n+1)

	for i := 1; i <= n; i++ {
		dp[i] = dp[i&(i-1)] + 1
	}

	return dp
}

// countBitsShift uses right shift relationship
func countBitsShift(n int) []int {
	dp := make([]int, n+1)

	for i := 1; i <= n; i++ {
		dp[i] = dp[i>>1] + (i & 1)
	}

	return dp
}

// countBitsOffset uses offset pattern with powers of 2
func countBitsOffset(n int) []int {
	dp := make([]int, n+1)
	offset := 1

	for i := 1; i <= n; i++ {
		if offset*2 == i {
			offset = i
		}
		dp[i] = dp[i-offset] + 1
	}

	return dp
}

// countBitsNaive uses built-in bit counting
func countBitsNaive(n int) []int {
	result := make([]int, n+1)
	for i := 0; i <= n; i++ {
		result[i] = bits.OnesCount(uint(i))
	}
	return result
}

// countBitsManual manually counts bits for each number
func countBitsManual(n int) []int {
	countOnes := func(num int) int {
		count := 0
		for num > 0 {
			count += num & 1
			num >>= 1
		}
		return count
	}

	result := make([]int, n+1)
	for i := 0; i <= n; i++ {
		result[i] = countOnes(i)
	}
	return result
}

// Test cases
func testCountBits() {
	testCases := []struct {
		input    int
		expected []int
	}{
		{0, []int{0}},
		{1, []int{0, 1}},
		{2, []int{0, 1, 1}},
		{5, []int{0, 1, 1, 2, 1, 2}},
		{8, []int{0, 1, 1, 2, 1, 2, 2, 3, 1}},
		{15, []int{0, 1, 1, 2, 1, 2, 2, 3, 1, 2, 2, 3, 2, 3, 3, 4}},
	}

	functions := map[string]func(int) []int{
		"Kernighan DP": countBitsKernighan,
		"Shift DP":     countBitsShift,
		"Offset DP":    countBitsOffset,
		"Naive":        countBitsNaive,
		"Manual":       countBitsManual,
	}

	for _, tc := range testCases {
		fmt.Printf("Input: n = %d\n", tc.input)
		fmt.Printf("Expected: %v\n", tc.expected)

		allPass := true
		for name, fn := range functions {
			result := fn(tc.input)
			fmt.Printf("Got (%s): %v\n", name, result)
			if !slicesEqual(result, tc.expected) {
				allPass = false
			}
		}

		fmt.Printf("Pass: %t\n\n", allPass)
	}
}

// demonstratePatterns shows bit counting patterns
func demonstratePatterns() {
	fmt.Println("Bit Counting Patterns Demonstration:")
	fmt.Println(strings.Repeat("=", 50))

	n := 15
	for i := 0; i <= n; i++ {
		binary := strconv.FormatInt(int64(i), 2)
		count := strings.Count(binary, "1")
		fmt.Printf("%2d: %4s -> %d bits\n", i, binary, count)
	}

	fmt.Println("\nKernighan relationship (i & (i-1)):")
	for i := 1; i <= 8; i++ {
		prev := i & (i - 1)
		fmt.Printf("dp[%d] = dp[%d] + 1\n", i, prev)
	}

	fmt.Println("\nShift relationship (i >> 1):")
	for i := 1; i <= 8; i++ {
		shifted := i >> 1
		lastBit := i & 1
		fmt.Printf("dp[%d] = dp[%d] + %d\n", i, shifted, lastBit)
	}

	fmt.Println()
}

// slicesEqual checks if two slices are equal
func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	demonstratePatterns()
	testCountBits()
}