package main

import (
	"fmt"
	"reflect"
)

// maxSlidingWindow finds the maximum value in each sliding window of size k.
// Time Complexity: O(n) - Each element is processed at most twice
// Space Complexity: O(k) - Deque stores at most k elements
func maxSlidingWindow(nums []int, k int) []int {
	if len(nums) == 0 || k == 0 {
		return []int{}
	}

	if k == 1 {
		return nums
	}

	// Deque to store indices in decreasing order of values
	var deque []int
	var result []int

	for i := 0; i < len(nums); i++ {
		// Remove indices outside current window
		for len(deque) > 0 && deque[0] <= i-k {
			deque = deque[1:]
		}

		// Remove indices of smaller elements (they'll never be maximum)
		for len(deque) > 0 && nums[deque[len(deque)-1]] <= nums[i] {
			deque = deque[:len(deque)-1]
		}

		// Add current index
		deque = append(deque, i)

		// Add maximum to result when window is complete
		if i >= k-1 {
			result = append(result, nums[deque[0]])
		}
	}

	return result
}

func main() {
	type testCase struct {
		nums []int
		k    int
	}

	testCases := []testCase{
		{[]int{1, 3, -1, -3, 5, 3, 6, 7}, 3},
		{[]int{1}, 1},
		{[]int{1, -1}, 1},
		{[]int{9, 11}, 2},
		{[]int{4, -2}, 2},
		{[]int{1, 3, 1, 2, 0, 5}, 3},
		{[]int{7, 2, 4}, 2},
		{[]int{1, 3, -1, -3, 5, 3, 6, 7}, 1},
	}

	expected := [][]int{
		{3, 3, 5, 5, 6, 7},
		{1},
		{1, -1},
		{11},
		{4},
		{3, 3, 2, 5},
		{7, 4},
		{1, 3, -1, -3, 5, 3, 6, 7},
	}

	fmt.Println("Testing maxSlidingWindow function:")
	fmt.Println("====================================")

	for i, tc := range testCases {
		result := maxSlidingWindow(tc.nums, tc.k)
		status := "✓"
		if !reflect.DeepEqual(result, expected[i]) {
			status = "✗"
		}

		fmt.Printf("Test %d: %s\n", i+1, status)
		fmt.Printf("  Input:    nums = %v, k = %d\n", tc.nums, tc.k)
		fmt.Printf("  Output:   %v\n", result)
		fmt.Printf("  Expected: %v\n", expected[i])
		fmt.Println()
	}
}
