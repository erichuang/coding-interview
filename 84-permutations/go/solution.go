package main

import (
	"fmt"
	"sort"
)

// permute generates all possible permutations of distinct integers.
// Time Complexity: O(n × n!) - Generate n! permutations, each taking O(n) to construct
// Space Complexity: O(n) - Recursion depth and used array
func permute(nums []int) [][]int {
	var result [][]int
	used := make([]bool, len(nums))

	var backtrack func(currentPermutation []int)
	backtrack = func(currentPermutation []int) {
		// Base case: permutation is complete
		if len(currentPermutation) == len(nums) {
			// Make a copy of current permutation
			perm := make([]int, len(currentPermutation))
			copy(perm, currentPermutation)
			result = append(result, perm)
			return
		}

		// Try each unused number
		for i := 0; i < len(nums); i++ {
			if !used[i] {
				// Choose
				currentPermutation = append(currentPermutation, nums[i])
				used[i] = true

				// Explore
				backtrack(currentPermutation)

				// Unchoose (backtrack)
				currentPermutation = currentPermutation[:len(currentPermutation)-1]
				used[i] = false
			}
		}
	}

	backtrack([]int{})
	return result
}

// permuteSwap alternative implementation using swapping approach.
// Time Complexity: O(n × n!)
// Space Complexity: O(n) - Recursion depth only
func permuteSwap(nums []int) [][]int {
	var result [][]int
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	var backtrack func(start int)
	backtrack = func(start int) {
		// Base case: permutation is complete
		if start == len(numsCopy) {
			// Make a copy of current permutation
			perm := make([]int, len(numsCopy))
			copy(perm, numsCopy)
			result = append(result, perm)
			return
		}

		// Try each number for current position
		for i := start; i < len(numsCopy); i++ {
			// Swap current number to start position
			numsCopy[start], numsCopy[i] = numsCopy[i], numsCopy[start]

			// Recursively fill next position
			backtrack(start + 1)

			// Backtrack: restore original order
			numsCopy[start], numsCopy[i] = numsCopy[i], numsCopy[start]
		}
	}

	backtrack(0)
	return result
}

func main() {
	testCases := [][]int{
		{1, 2, 3},
		{0, 1},
		{1},
		{1, 2},
		{1, 2, 3, 4},
	}

	fmt.Println("Testing permute functions:")
	fmt.Println("=========================")

	for i, nums := range testCases {
		// Make copies to avoid modification
		nums1 := make([]int, len(nums))
		nums2 := make([]int, len(nums))
		copy(nums1, nums)
		copy(nums2, nums)

		result1 := permute(nums1)
		result2 := permuteSwap(nums2)

		// Sort for comparison (order may vary)
		sort.Slice(result1, func(a, b int) bool {
			for k := 0; k < len(result1[a]) && k < len(result1[b]); k++ {
				if result1[a][k] != result1[b][k] {
					return result1[a][k] < result1[b][k]
				}
			}
			return len(result1[a]) < len(result1[b])
		})

		sort.Slice(result2, func(a, b int) bool {
			for k := 0; k < len(result2[a]) && k < len(result2[b]); k++ {
				if result2[a][k] != result2[b][k] {
					return result2[a][k] < result2[b][k]
				}
			}
			return len(result2[a]) < len(result2[b])
		})

		status1 := "✓"
		status2 := "✓"
		if len(result1) != len(result2) {
			status2 = "✗"
		}

		fmt.Printf("Test %d:\n", i+1)
		fmt.Printf("  Input:           %v\n", nums)
		fmt.Printf("  Backtrack result: %d permutations %s\n", len(result1), status1)
		fmt.Printf("  Swap result:     %d permutations %s\n", len(result2), status2)
		if len(nums) <= 3 { // Only show full results for small inputs
			fmt.Printf("  All permutations: %v\n", result1)
		}
		fmt.Println()
	}
}
