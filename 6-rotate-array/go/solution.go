package main

import (
	"fmt"
	"reflect"
)

// rotate rotates array to the right by k steps in-place.
// Time Complexity: O(n)
// Space Complexity: O(1)
func rotate(nums []int, k int) {
	n := len(nums)
	k = k % n // Handle k > n

	if k == 0 {
		return
	}

	// Reverse entire array
	reverse(nums, 0, n-1)

	// Reverse first k elements
	reverse(nums, 0, k-1)

	// Reverse remaining elements
	reverse(nums, k, n-1)
}

// reverse reverses array elements between start and end indices
func reverse(nums []int, start, end int) {
	for start < end {
		nums[start], nums[end] = nums[end], nums[start]
		start++
		end--
	}
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		k        int
		expected []int
	}{
		{[]int{1, 2, 3, 4, 5, 6, 7}, 3, []int{5, 6, 7, 1, 2, 3, 4}},
		{[]int{-1, -100, 3, 99}, 2, []int{3, 99, -1, -100}},
		{[]int{1, 2, 3}, 4, []int{3, 1, 2}}, // k > length
		{[]int{1, 2, 3}, 0, []int{1, 2, 3}}, // k = 0
	}

	for i, tc := range testCases {
		// Make a copy since rotate modifies in-place
		nums := make([]int, len(tc.nums))
		copy(nums, tc.nums)

		rotate(nums, tc.k)
		if !reflect.DeepEqual(nums, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, nums)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
