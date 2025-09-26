package main

import (
	"fmt"
	"reflect"
)

// twoSum finds two numbers in the array that add up to the target.
// Time Complexity: O(n)
// Space Complexity: O(n)
func twoSum(nums []int, target int) []int {
	// Hash map to store number -> index mapping
	numToIndex := make(map[int]int)

	for i, num := range nums {
		complement := target - num

		// Check if complement exists in hash map
		if idx, found := numToIndex[complement]; found {
			return []int{idx, i}
		}

		// Store current number and its index
		numToIndex[num] = i
	}

	// Should never reach here based on problem constraints
	return []int{}
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		target   int
		expected []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{0, 1}},
		{[]int{3, 2, 4}, 6, []int{1, 2}},
		{[]int{3, 3}, 6, []int{0, 1}},
	}

	for i, tc := range testCases {
		result := twoSum(tc.nums, tc.target)
		if !reflect.DeepEqual(result, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
