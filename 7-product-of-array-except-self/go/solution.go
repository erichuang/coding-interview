package main

import (
	"fmt"
	"reflect"
)

// productExceptSelf returns array where each element is product of all other elements.
// Time Complexity: O(n)
// Space Complexity: O(1) excluding output array
func productExceptSelf(nums []int) []int {
	n := len(nums)
	result := make([]int, n)

	// Initialize result array with 1s
	for i := range result {
		result[i] = 1
	}

	// First pass: calculate left products
	for i := 1; i < n; i++ {
		result[i] = result[i-1] * nums[i-1]
	}

	// Second pass: calculate right products and multiply with left products
	rightProduct := 1
	for i := n - 1; i >= 0; i-- {
		result[i] *= rightProduct
		rightProduct *= nums[i]
	}

	return result
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected []int
	}{
		{[]int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{[]int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{[]int{2, 3}, []int{3, 2}},
	}

	for i, tc := range testCases {
		result := productExceptSelf(tc.nums)
		if !reflect.DeepEqual(result, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
