package main

import "fmt"

// search finds the target value in a rotated sorted array.
// Time Complexity: O(log n)
// Space Complexity: O(1)
func search(nums []int, target int) int {
	left, right := 0, len(nums)-1

	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] == target {
			return mid
		}

		// Determine which half is properly sorted
		if nums[left] <= nums[mid] { // Left half is sorted
			// Check if target is in the sorted left half
			if nums[left] <= target && target < nums[mid] {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else { // Right half is sorted
			// Check if target is in the sorted right half
			if nums[mid] < target && target <= nums[right] {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	return -1
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		target   int
		expected int
	}{
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0, 4},
		{[]int{4, 5, 6, 7, 0, 1, 2}, 3, -1},
		{[]int{1}, 0, -1},
		{[]int{1}, 1, 0},
		{[]int{1, 3}, 3, 1},
		{[]int{3, 1}, 1, 1},
		{[]int{5, 1, 3}, 3, 2},
	}

	for i, tc := range testCases {
		result := search(tc.nums, tc.target)
		status := "✓"
		if result != tc.expected {
			status = "✗"
		}
		fmt.Printf("Test %d: %s search(%v, %d) = %d, expected %d\n",
			i+1, status, tc.nums, tc.target, result, tc.expected)
	}
}
