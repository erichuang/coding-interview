package main

import "fmt"

// mergeSort sorts an array using the merge sort algorithm.
// Time Complexity: O(n log n)
// Space Complexity: O(n)
func mergeSort(nums []int) []int {
	if len(nums) <= 1 {
		result := make([]int, len(nums))
		copy(result, nums)
		return result
	}

	// Divide: Split array into two halves
	mid := len(nums) / 2
	left := mergeSort(nums[:mid])
	right := mergeSort(nums[mid:])

	// Conquer: Merge the sorted halves
	return merge(left, right)
}

// merge combines two sorted arrays into a single sorted array.
func merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	// Compare elements and merge in sorted order
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	// Add remaining elements from left array
	for i < len(left) {
		result = append(result, left[i])
		i++
	}

	// Add remaining elements from right array
	for j < len(right) {
		result = append(result, right[j])
		j++
	}

	return result
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected []int
	}{
		{[]int{5, 2, 3, 1}, []int{1, 2, 3, 5}},
		{[]int{5, 1, 1, 2, 0, 0}, []int{0, 0, 1, 1, 2, 5}},
		{[]int{1}, []int{1}},
		{[]int{}, []int{}},
		{[]int{3, 2, 1}, []int{1, 2, 3}},
		{[]int{1, 2, 3}, []int{1, 2, 3}},
		{[]int{5, 4, 3, 2, 1}, []int{1, 2, 3, 4, 5}},
		{[]int{1, 3, 2, 4}, []int{1, 2, 3, 4}},
	}

	for i, tc := range testCases {
		result := mergeSort(tc.nums)
		status := "✓"
		if !slicesEqual(result, tc.expected) {
			status = "✗"
		}
		fmt.Printf("Test %d: %s mergeSort(%v) = %v, expected %v\n",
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
