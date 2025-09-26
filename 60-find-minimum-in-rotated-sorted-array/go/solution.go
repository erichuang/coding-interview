package main

import "fmt"

// findMin finds the minimum element in a rotated sorted array.
// Time Complexity: O(log n)
// Space Complexity: O(1)
func findMin(nums []int) int {
	left, right := 0, len(nums)-1

	// If array is not rotated, first element is minimum
	if nums[left] <= nums[right] {
		return nums[left]
	}

	for left < right {
		mid := left + (right-left)/2

		// If mid element is greater than rightmost element,
		// minimum must be in the right half
		if nums[mid] > nums[right] {
			left = mid + 1
		} else {
			// If mid element is less than or equal to rightmost element,
			// minimum is in the left half (including mid)
			right = mid
		}
	}

	return nums[left]
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected int
	}{
		{[]int{3, 4, 5, 1, 2}, 1},
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0},
		{[]int{11, 13, 15, 17}, 11},
		{[]int{1}, 1},
		{[]int{2, 1}, 1},
		{[]int{1, 2}, 1},
		{[]int{3, 1, 2}, 1},
		{[]int{2, 3, 1}, 1},
	}

	for i, tc := range testCases {
		result := findMin(tc.nums)
		status := "✓"
		if result != tc.expected {
			status = "✗"
		}
		fmt.Printf("Test %d: %s findMin(%v) = %d, expected %d\n",
			i+1, status, tc.nums, result, tc.expected)
	}
}
