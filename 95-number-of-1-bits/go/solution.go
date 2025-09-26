/*
Number of 1 Bits - Bit Manipulation

Problem: Count the number of set bits (1s) in the binary representation of an integer.

Multiple approaches:
1. Check each bit using n & 1
2. Brian Kernighan's algorithm using n & (n-1)
3. Built-in functions

Time Complexity: O(log n) for approach 1, O(k) for approach 2, O(1) for approach 3
Space Complexity: O(1) - All approaches use constant space
*/

package main

import (
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

// hammingWeightBasic counts set bits using basic bit checking
func hammingWeightBasic(n uint32) int {
	count := 0
	for n != 0 {
		count += int(n & 1) // Check if least significant bit is 1
		n >>= 1             // Right shift to check next bit
	}
	return count
}

// hammingWeightKernighan uses Brian Kernighan's algorithm
func hammingWeightKernighan(n uint32) int {
	count := 0
	for n != 0 {
		n &= n - 1 // Turn off rightmost set bit
		count++
	}
	return count
}

// hammingWeightBuiltin uses Go's built-in bits.OnesCount
func hammingWeightBuiltin(n uint32) int {
	return bits.OnesCount32(n)
}

// hammingWeightString uses string manipulation (for educational purposes)
func hammingWeightString(n uint32) int {
	binary := strconv.FormatUint(uint64(n), 2)
	return strings.Count(binary, "1")
}

// hammingWeightLookupTable uses lookup table for 4-bit chunks
func hammingWeightLookupTable(n uint32) int {
	// Precomputed lookup table for 4-bit values (0-15)
	lookup := [16]int{0, 1, 1, 2, 1, 2, 2, 3, 1, 2, 2, 3, 2, 3, 3, 4}

	count := 0
	for n != 0 {
		count += lookup[n&0xF] // Process 4 bits at a time
		n >>= 4
	}
	return count
}

// hammingWeightParallel uses parallel bit counting
func hammingWeightParallel(n uint32) int {
	// Count bits in parallel using divide and conquer
	n = n - ((n >> 1) & 0x55555555)
	n = (n & 0x33333333) + ((n >> 2) & 0x33333333)
	n = (n + (n >> 4)) & 0x0F0F0F0F
	n = n + (n >> 8)
	n = n + (n >> 16)
	return int(n & 0x3F)
}

// Test cases
func testHammingWeight() {
	testCases := []struct {
		input    uint32
		expected int
	}{
		{11, 3},        // 1011 -> 3 ones
		{128, 1},       // 10000000 -> 1 one
		{2147483645, 30}, // Many ones
		{1, 1},         // 1 -> 1 one
		{0, 0},         // 0 -> 0 ones (edge case)
		{255, 8},       // 11111111 -> 8 ones
		{1024, 1},      // 10000000000 -> 1 one
		{2047, 11},     // 11111111111 -> 11 ones
	}

	functions := map[string]func(uint32) int{
		"Basic":    hammingWeightBasic,
		"Kernighan": hammingWeightKernighan,
		"Built-in": hammingWeightBuiltin,
		"String":   hammingWeightString,
		"Lookup":   hammingWeightLookupTable,
		"Parallel": hammingWeightParallel,
	}

	for _, tc := range testCases {
		fmt.Printf("Input: %d (binary: %b)\n", tc.input, tc.input)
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

// demonstrateKernighanAlgorithm shows Brian Kernighan's algorithm step by step
func demonstrateKernighanAlgorithm() {
	fmt.Println("Brian Kernighan's Algorithm Demonstration:")
	fmt.Println(strings.Repeat("=", 50))

	n := uint32(12) // Binary: 1100
	originalN := n
	step := 1

	fmt.Printf("Original number: %d (binary: %b)\n\n", originalN, originalN)

	for n != 0 {
		fmt.Printf("Step %d:\n", step)
		fmt.Printf("  n = %d (binary: %b)\n", n, n)
		fmt.Printf("  n-1 = %d (binary: %b)\n", n-1, n-1)
		n &= n - 1
		fmt.Printf("  n & (n-1) = %d (binary: %b)\n", n, n)
		fmt.Printf("  Removed one set bit\n\n")
		step++
	}

	fmt.Printf("Total set bits removed: %d\n\n", step-1)
}

func main() {
	demonstrateKernighanAlgorithm()
	testHammingWeight()
}