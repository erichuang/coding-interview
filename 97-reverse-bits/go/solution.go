/*
Reverse Bits - Bit Manipulation

Problem: Reverse bits of a 32-bit unsigned integer.

Multiple approaches:
1. Bit by bit processing
2. Divide and conquer with bit swapping
3. Lookup table for bytes

Time Complexity: O(1) - Fixed 32 operations
Space Complexity: O(1) - Constant extra space
*/

package main

import (
	"fmt"
	"strconv"
)

// reverseBitsIterative processes each bit from right to left
func reverseBitsIterative(n uint32) uint32 {
	var result uint32 = 0
	for i := 0; i < 32; i++ {
		result = (result << 1) | (n & 1)
		n >>= 1
	}
	return result
}

// reverseBitsDivideConquer uses divide and conquer approach
func reverseBitsDivideConquer(n uint32) uint32 {
	// Swap odd and even bits
	n = ((n & 0xAAAAAAAA) >> 1) | ((n & 0x55555555) << 1)

	// Swap consecutive pairs
	n = ((n & 0xCCCCCCCC) >> 2) | ((n & 0x33333333) << 2)

	// Swap nibbles (4-bit groups)
	n = ((n & 0xF0F0F0F0) >> 4) | ((n & 0x0F0F0F0F) << 4)

	// Swap bytes
	n = ((n & 0xFF00FF00) >> 8) | ((n & 0x00FF00FF) << 8)

	// Swap 16-bit halves
	n = (n >> 16) | (n << 16)

	return n
}

// reverseBitsLookup uses lookup table for bytes
func reverseBitsLookup(n uint32) uint32 {
	// Precomputed lookup table for byte reversal (0-255)
	lookup := [256]uint32{
		0, 128, 64, 192, 32, 160, 96, 224, 16, 144, 80, 208, 48, 176, 112, 240,
		8, 136, 72, 200, 40, 168, 104, 232, 24, 152, 88, 216, 56, 184, 120, 248,
		4, 132, 68, 196, 36, 164, 100, 228, 20, 148, 84, 212, 52, 180, 116, 244,
		12, 140, 76, 204, 44, 172, 108, 236, 28, 156, 92, 220, 60, 188, 124, 252,
		2, 130, 66, 194, 34, 162, 98, 226, 18, 146, 82, 210, 50, 178, 114, 242,
		10, 138, 74, 202, 42, 170, 106, 234, 26, 154, 90, 218, 58, 186, 122, 250,
		6, 134, 70, 198, 38, 166, 102, 230, 22, 150, 86, 214, 54, 182, 118, 246,
		14, 142, 78, 206, 46, 174, 110, 238, 30, 158, 94, 222, 62, 190, 126, 254,
		1, 129, 65, 193, 33, 161, 97, 225, 17, 145, 81, 209, 49, 177, 113, 241,
		9, 137, 73, 201, 41, 169, 105, 233, 25, 153, 89, 217, 57, 185, 121, 249,
		5, 133, 69, 197, 37, 165, 101, 229, 21, 149, 85, 213, 53, 181, 117, 245,
		13, 141, 77, 205, 45, 173, 109, 237, 29, 157, 93, 221, 61, 189, 125, 253,
		3, 131, 67, 195, 35, 163, 99, 227, 19, 147, 83, 211, 51, 179, 115, 243,
		11, 139, 75, 203, 43, 171, 107, 235, 27, 155, 91, 219, 59, 187, 123, 251,
		7, 135, 71, 199, 39, 167, 103, 231, 23, 151, 87, 215, 55, 183, 119, 247,
		15, 143, 79, 207, 47, 175, 111, 239, 31, 159, 95, 223, 63, 191, 127, 255,
	}

	var result uint32 = 0
	for i := 0; i < 4; i++ {
		byteVal := (n >> (i * 8)) & 0xFF
		result |= lookup[byteVal] << (24 - i*8)
	}

	return result
}

// reverseBitsString uses string manipulation (educational)
func reverseBitsString(n uint32) uint32 {
	// Convert to 32-bit binary string
	binary := fmt.Sprintf("%032b", n)

	// Reverse the string
	runes := []rune(binary)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	// Convert back to integer
	reversed, _ := strconv.ParseUint(string(runes), 2, 32)
	return uint32(reversed)
}

// Test cases
func testReverseBits() {
	testCases := []struct {
		input    uint32
		expected uint32
	}{
		{0b00000010100101000001111010011100, 964176192},
		{0b11111111111111111111111111111101, 3221225471},
		{0, 0},
		{0xFFFFFFFF, 0xFFFFFFFF},
		{1, 0x80000000},
		{0x80000000, 1},
		{0x12345678, 0x1E6A2C48},
	}

	functions := map[string]func(uint32) uint32{
		"Iterative":        reverseBitsIterative,
		"Divide & Conquer": reverseBitsDivideConquer,
		"Lookup Table":     reverseBitsLookup,
		"String Method":    reverseBitsString,
	}

	for _, tc := range testCases {
		fmt.Printf("Input: %032b (%d)\n", tc.input, tc.input)
		fmt.Printf("Expected: %032b (%d)\n", tc.expected, tc.expected)

		allPass := true
		for name, fn := range functions {
			result := fn(tc.input)
			fmt.Printf("Got (%s): %032b (%d)\n", name, result, result)
			if result != tc.expected {
				allPass = false
			}
		}

		fmt.Printf("Pass: %t\n\n", allPass)
	}
}

// demonstrateDivideConquer shows step-by-step divide and conquer
func demonstrateDivideConquer() {
	fmt.Println("Divide and Conquer Demonstration:")
	fmt.Println("==================================================")

	n := uint32(0b11010010) // 8-bit example for clarity
	fmt.Printf("Original: %08b\n", n)

	// Step 1: Swap odd and even bits
	n = ((n & 0xAA) >> 1) | ((n & 0x55) << 1)
	fmt.Printf("After swapping odd/even: %08b\n", n)

	// Step 2: Swap pairs
	n = ((n & 0xCC) >> 2) | ((n & 0x33) << 2)
	fmt.Printf("After swapping pairs: %08b\n", n)

	// Step 3: Swap nibbles
	n = ((n & 0xF0) >> 4) | ((n & 0x0F) << 4)
	fmt.Printf("After swapping nibbles: %08b\n\n", n)
}

func main() {
	demonstrateDivideConquer()
	testReverseBits()
}