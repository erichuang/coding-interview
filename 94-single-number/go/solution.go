/*
Single Number - Bit Manipulation

Problem: Find the element that appears once while all others appear twice.

Approach: Use XOR operation
- XOR has properties: a ⊕ a = 0, a ⊕ 0 = a
- XORing all elements cancels out pairs, leaves single element

Time Complexity: O(n) - Single pass through array
Space Complexity: O(1) - Only using one variable
*/

package main

import "fmt"

// singleNumber finds the single number using XOR bit manipulation
func singleNumber(nums []int) int {
	result := 0
	for _, num := range nums {
		result ^= num
	}
	return result
}

// singleNumberSetApproach uses mathematical relationship for educational purposes
// 2 * (sum of unique numbers) - (sum of all numbers) = single number
func singleNumberSetApproach(nums []int) int {
	uniqueSum := 0
	totalSum := 0
	seen := make(map[int]bool)

	for _, num := range nums {
		totalSum += num
		if !seen[num] {
			uniqueSum += num
			seen[num] = true
		}
	}

	return 2*uniqueSum - totalSum
}

// singleNumberHashApproach uses hash table (for educational purposes)
func singleNumberHashApproach(nums []int) int {
	count := make(map[int]int)

	// Count occurrences
	for _, num := range nums {
		count[num]++
	}

	// Find element with count 1
	for num, freq := range count {
		if freq == 1 {
			return num
		}
	}

	return -1 // Should never reach here with valid input
}

// Test cases
func testSingleNumber() {
	testCases := []struct {
		input    []int
		expected int
	}{
		{[]int{2, 2, 1}, 1},
		{[]int{4, 1, 2, 1, 2}, 4},
		{[]int{1}, 1},
		{[]int{0, 1, 0}, 1},
		{[]int{-1, -1, 2}, 2},
		{[]int{1, 2, 3, 2, 1}, 3},
	}

	for _, tc := range testCases {
		result1 := singleNumber(tc.input)
		result2 := singleNumberSetApproach(tc.input)
		result3 := singleNumberHashApproach(tc.input)

		fmt.Printf("Input: %v\n", tc.input)
		fmt.Printf("Expected: %d\n", tc.expected)
		fmt.Printf("Got (XOR): %d\n", result1)
		fmt.Printf("Got (set): %d\n", result2)
		fmt.Printf("Got (hash): %d\n", result3)

		pass := result1 == tc.expected &&
			result2 == tc.expected &&
			result3 == tc.expected
		fmt.Printf("Pass: %t\n\n", pass)
	}
}

// demonstrateXORProperties shows XOR properties for educational purposes
func demonstrateXORProperties() {
	fmt.Println("XOR Properties Demonstration:")
	fmt.Println("=" + "=================================")

	// Self-inverse property
	a := 5
	fmt.Printf("%d ⊕ %d = %d\n", a, a, a^a)

	// Identity property
	fmt.Printf("%d ⊕ 0 = %d\n", a, a^0)

	// Commutative property
	b := 3
	fmt.Printf("%d ⊕ %d = %d, %d ⊕ %d = %d\n", a, b, a^b, b, a, b^a)

	// Associative property
	c := 7
	fmt.Printf("(%d ⊕ %d) ⊕ %d = %d\n", a, b, c, (a^b)^c)
	fmt.Printf("%d ⊕ (%d ⊕ %d) = %d\n", a, b, c, a^(b^c))

	fmt.Println("\nExample with pairs:")
	nums := []int{4, 1, 2, 1, 2}
	result := 0
	for i, num := range nums {
		result ^= num
		fmt.Printf("Step %d: %d (after XOR with %d)\n", i+1, result, num)
	}
	fmt.Printf("Final result: %d\n\n", result)
}

func main() {
	demonstrateXORProperties()
	testSingleNumber()
}
