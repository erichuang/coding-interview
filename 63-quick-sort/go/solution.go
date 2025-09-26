package main

import "fmt"

// quickSort sorts an array using the quicksort algorithm.
// Time Complexity: O(n log n) average, O(n²) worst case
// Space Complexity: O(log n) average, O(n) worst case
func quickSort(nums []int) []int {
	// Create a copy to avoid modifying the original array
	result := make([]int, len(nums))
	copy(result, nums)

	if len(result) > 0 {
		quickSortHelper(result, 0, len(result)-1)
	}

	return result
}

// quickSortHelper is a recursive helper function for quicksort.
func quickSortHelper(nums []int, low, high int) {
	if low < high {
		// Partition the array and get the pivot index
		pivotIndex := partition(nums, low, high)

		// Recursively sort elements before and after partition
		quickSortHelper(nums, low, pivotIndex-1)
		quickSortHelper(nums, pivotIndex+1, high)
	}
}

// partition places pivot in correct position and partitions the array.
func partition(nums []int, low, high int) int {
	// Choose the rightmost element as pivot
	pivot := nums[high]

	// Index of smaller element (indicates right position of pivot)
	i := low - 1

	for j := low; j < high; j++ {
		// If current element is smaller than or equal to pivot
		if nums[j] <= pivot {
			i++
			nums[i], nums[j] = nums[j], nums[i]
		}
	}

	// Place pivot in correct position
	nums[i+1], nums[high] = nums[high], nums[i+1]
	return i + 1
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected []int
	}{
		{[]int{3, 6, 8, 10, 1, 2, 1}, []int{1, 1, 2, 3, 6, 8, 10}},
		{[]int{5, 1, 1, 2, 0, 0}, []int{0, 0, 1, 1, 2, 5}},
		{[]int{1}, []int{1}},
		{[]int{}, []int{}},
		{[]int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{[]int{1, 2, 3, 4, 5}, []int{1, 2, 3, 4, 5}},
		{[]int{2, 1, 3}, []int{1, 2, 3}},
		{[]int{1, 3, 2, 4}, []int{1, 2, 3, 4}},
	}

	for i, tc := range testCases {
		result := quickSort(tc.nums)
		status := "✓"
		if !slicesEqual(result, tc.expected) {
			status = "✗"
		}
		fmt.Printf("Test %d: %s quickSort(%v) = %v, expected %v\n",
			i+1, status, tc.nums, result, tc.expected)
	}
}

// Helper function to compare slices for equality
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
