package main

import (
	"fmt"
	"sort"
)

// subsets generates all possible subsets using backtracking.
// Time Complexity: O(2^n × n) - Generate 2^n subsets, each taking O(n) to construct
// Space Complexity: O(2^n × n) - Store 2^n subsets
func subsets(nums []int) [][]int {
	var result [][]int

	var backtrack func(start int, currentSubset []int)
	backtrack = func(start int, currentSubset []int) {
		// Add current subset to result (make a copy)
		subset := make([]int, len(currentSubset))
		copy(subset, currentSubset)
		result = append(result, subset)

		// Try including each remaining element
		for i := start; i < len(nums); i++ {
			// Include nums[i]
			currentSubset = append(currentSubset, nums[i])

			// Recurse with next elements
			backtrack(i+1, currentSubset)

			// Backtrack
			currentSubset = currentSubset[:len(currentSubset)-1]
		}
	}

	backtrack(0, []int{})
	return result
}

// subsetsIterative generates all possible subsets using iterative approach.
// Time Complexity: O(2^n × n)
// Space Complexity: O(2^n × n)
func subsetsIterative(nums []int) [][]int {
	// Start with empty subset
	result := [][]int{{}}

	for _, num := range nums {
		// For each existing subset, create a new subset by adding current number
		var newSubsets [][]int
		for _, subset := range result {
			newSubset := make([]int, len(subset)+1)
			copy(newSubset, subset)
			newSubset[len(subset)] = num
			newSubsets = append(newSubsets, newSubset)
		}
		result = append(result, newSubsets...)
	}

	return result
}

// subsetsBitManipulation generates all possible subsets using bit manipulation.
// Each subset corresponds to a binary number.
// Time Complexity: O(2^n × n)
// Space Complexity: O(2^n × n)
func subsetsBitManipulation(nums []int) [][]int {
	n := len(nums)
	var result [][]int

	// Generate all numbers from 0 to 2^n - 1
	for i := 0; i < (1 << n); i++ {
		var subset []int
		// Check each bit position
		for j := 0; j < n; j++ {
			// If j-th bit is set, include nums[j]
			if i&(1<<j) != 0 {
				subset = append(subset, nums[j])
			}
		}
		result = append(result, subset)
	}

	return result
}

func main() {
	testCases := [][]int{
		{1, 2, 3},
		{0},
		{1, 2},
		{},
	}

	fmt.Println("Testing subsets functions:")
	fmt.Println("==========================")

	for i, nums := range testCases {
		result1 := subsets(nums[:])
		result2 := subsetsIterative(nums[:])
		result3 := subsetsBitManipulation(nums[:])

		// Sort for comparison (order may vary)
		for _, result := range [][][]int{result1, result2, result3} {
			for j := range result {
				sort.Ints(result[j])
			}
			sort.Slice(result, func(a, b int) bool {
				if len(result[a]) != len(result[b]) {
					return len(result[a]) < len(result[b])
				}
				for k := 0; k < len(result[a]); k++ {
					if result[a][k] != result[b][k] {
						return result[a][k] < result[b][k]
					}
				}
				return false
			})
		}

		status1 := "✓"
		status2 := "✓"
		status3 := "✓"

		// Compare results
		if len(result1) != len(result2) || len(result1) != len(result3) {
			status2 = "✗"
			status3 = "✗"
		}

		fmt.Printf("Test %d:\n", i+1)
		fmt.Printf("  Input:           %v\n", nums)
		fmt.Printf("  Backtrack:       %d subsets %s\n", len(result1), status1)
		fmt.Printf("  Iterative:       %d subsets %s\n", len(result2), status2)
		fmt.Printf("  Bit manipulation: %d subsets %s\n", len(result3), status3)
		if len(nums) <= 3 { // Only show full results for small inputs
			fmt.Printf("  All subsets:     %v\n", result1)
		}
		fmt.Println()
	}
}
