package main

import (
	"fmt"
	"sort"
)

// containsDuplicate checks if array contains duplicate using hash set approach.
// Time Complexity: O(n)
// Space Complexity: O(n)
func containsDuplicate(nums []int) bool {
	seen := make(map[int]bool)

	for _, num := range nums {
		if seen[num] {
			return true
		}
		seen[num] = true
	}

	return false
}

// containsDuplicateSorting checks if array contains duplicate using sorting approach.
// Time Complexity: O(n log n)
// Space Complexity: O(n) for copying array (or O(1) if modifying original)
func containsDuplicateSorting(nums []int) bool {
	if len(nums) <= 1 {
		return false
	}

	// Create a copy to avoid modifying original array
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	sort.Ints(numsCopy)

	for i := 1; i < len(numsCopy); i++ {
		if numsCopy[i] == numsCopy[i-1] {
			return true
		}
	}

	return false
}

// containsDuplicateCounter checks if array contains duplicate using frequency count.
// Time Complexity: O(n)
// Space Complexity: O(n)
func containsDuplicateCounter(nums []int) bool {
	counter := make(map[int]int)

	for _, num := range nums {
		counter[num]++
		if counter[num] > 1 {
			return true
		}
	}

	return false
}

// containsDuplicateSetLength checks if array contains duplicate by comparing lengths.
// Time Complexity: O(n)
// Space Complexity: O(n)
func containsDuplicateSetLength(nums []int) bool {
	uniqueNums := make(map[int]bool)

	for _, num := range nums {
		uniqueNums[num] = true
	}

	return len(nums) != len(uniqueNums)
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected bool
	}{
		{[]int{1, 2, 3, 1}, true},
		{[]int{1, 2, 3, 4}, false},
		{[]int{1, 1, 1, 3, 3, 4, 3, 2, 4, 2}, true},
		{[]int{1}, false},
		{[]int{}, false},
		{[]int{1, 2}, false},
		{[]int{2, 2}, true},
		{[]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 0}, false},
	}

	for i, tc := range testCases {
		result1 := containsDuplicate(copySlice(tc.nums))
		result2 := containsDuplicateSorting(copySlice(tc.nums))
		result3 := containsDuplicateCounter(copySlice(tc.nums))
		result4 := containsDuplicateSetLength(copySlice(tc.nums))

		status1 := "✓"
		if result1 != tc.expected {
			status1 = "✗"
		}

		status2 := "✓"
		if result2 != tc.expected {
			status2 = "✗"
		}

		status3 := "✓"
		if result3 != tc.expected {
			status3 = "✗"
		}

		status4 := "✓"
		if result4 != tc.expected {
			status4 = "✗"
		}

		fmt.Printf("Test %d: %s set(%v) = %t\n", i+1, status1, tc.nums, result1)
		fmt.Printf("         %s sorting(%v) = %t\n", status2, tc.nums, result2)
		fmt.Printf("         %s counter(%v) = %t\n", status3, tc.nums, result3)
		fmt.Printf("         %s set_length(%v) = %t, expected %t\n", status4, tc.nums, result4, tc.expected)
	}
}

// Helper function to copy slice
func copySlice(nums []int) []int {
	result := make([]int, len(nums))
	copy(result, nums)
	return result
}
