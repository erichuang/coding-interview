package main

import (
	"fmt"
)

// findDisappearedNumbers finds all disappeared numbers using hash set approach
func findDisappearedNumbers(nums []int) []int {
	n := len(nums)
	present := make(map[int]bool)

	// Mark all present numbers
	for _, num := range nums {
		present[num] = true
	}

	// Find missing numbers
	var missing []int
	for i := 1; i <= n; i++ {
		if !present[i] {
			missing = append(missing, i)
		}
	}

	return missing
}

// findDisappearedNumbersMark finds all disappeared numbers using marking approach (optimal)
func findDisappearedNumbersMark(nums []int) []int {
	n := len(nums)

	// Mark numbers as present by making indices negative
	for _, num := range nums {
		index := abs(num) - 1 // Convert to 0-based index
		if nums[index] > 0 {
			nums[index] = -nums[index]
		}
	}

	// Find indices with positive values (missing numbers)
	var missing []int
	for i := 0; i < n; i++ {
		if nums[i] > 0 {
			missing = append(missing, i+1) // Convert back to 1-based
		}
	}

	// Restore original array (optional)
	for i := 0; i < n; i++ {
		nums[i] = abs(nums[i])
	}

	return missing
}

// findDisappearedNumbersCyclic finds all disappeared numbers using cyclic sort approach
func findDisappearedNumbersCyclic(nums []int) []int {
	n := len(nums)
	i := 0

	// Place each number at its correct position
	for i < n {
		correctPos := nums[i] - 1 // Convert to 0-based index
		if nums[i] != nums[correctPos] {
			// Swap to place number at correct position
			nums[i], nums[correctPos] = nums[correctPos], nums[i]
		} else {
			i++
		}
	}

	// Find missing numbers
	var missing []int
	for i := 0; i < n; i++ {
		if nums[i] != i+1 {
			missing = append(missing, i+1)
		}
	}

	return missing
}

// findDisappearedNumbersBoolean finds all disappeared numbers using boolean array approach
func findDisappearedNumbersBoolean(nums []int) []int {
	n := len(nums)
	present := make([]bool, n+1) // Index 0 unused

	// Mark present numbers
	for _, num := range nums {
		present[num] = true
	}

	// Find missing numbers
	var missing []int
	for i := 1; i <= n; i++ {
		if !present[i] {
			missing = append(missing, i)
		}
	}

	return missing
}

// Helper function to get absolute value
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Helper function to compare slices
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
	testCases := []struct {
		nums     []int
		expected []int
	}{
		{[]int{4, 3, 2, 7, 8, 2, 3, 1}, []int{5, 6}},
		{[]int{1, 1}, []int{2}},
		{[]int{1, 2, 3, 4, 5}, []int{}},
		{[]int{2, 2, 2, 2}, []int{1, 3, 4}},
		{[]int{1}, []int{}},
		{[]int{2}, []int{1}},
		{[]int{5, 4, 6, 7, 9, 3, 10, 9, 5, 6}, []int{1, 2, 8}},
	}

	for i, tc := range testCases {
		// Make copies for each function call since some modify the slice
		nums1 := make([]int, len(tc.nums))
		nums2 := make([]int, len(tc.nums))
		nums3 := make([]int, len(tc.nums))
		nums4 := make([]int, len(tc.nums))
		copy(nums1, tc.nums)
		copy(nums2, tc.nums)
		copy(nums3, tc.nums)
		copy(nums4, tc.nums)

		result1 := findDisappearedNumbers(nums1)
		result2 := findDisappearedNumbersMark(nums2)
		result3 := findDisappearedNumbersCyclic(nums3)
		result4 := findDisappearedNumbersBoolean(nums4)

		status1 := "✓"
		if !slicesEqual(result1, tc.expected) {
			status1 = "✗"
		}

		status2 := "✓"
		if !slicesEqual(result2, tc.expected) {
			status2 = "✗"
		}

		status3 := "✓"
		if !slicesEqual(result3, tc.expected) {
			status3 = "✗"
		}

		status4 := "✓"
		if !slicesEqual(result4, tc.expected) {
			status4 = "✗"
		}

		fmt.Printf("Test %d: %s set(%v) = %v\n", i+1, status1, tc.nums, result1)
		fmt.Printf("         %s mark(%v) = %v\n", status2, tc.nums, result2)
		fmt.Printf("         %s cyclic(%v) = %v\n", status3, tc.nums, result3)
		fmt.Printf("         %s boolean(%v) = %v, expected %v\n", status4, tc.nums, result4, tc.expected)
	}
}
