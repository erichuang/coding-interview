package main

import "fmt"

// firstMissingPositive finds the first missing positive integer.
// Time Complexity: O(n)
// Space Complexity: O(1)
func firstMissingPositive(nums []int) int {
	n := len(nums)

	// First pass: place each positive integer x at index x-1
	for i := 0; i < n; i++ {
		for nums[i] >= 1 && nums[i] <= n && nums[nums[i]-1] != nums[i] {
			// Swap nums[i] with nums[nums[i]-1]
			nums[nums[i]-1], nums[i] = nums[i], nums[nums[i]-1]
		}
	}

	// Second pass: find first missing positive
	for i := 0; i < n; i++ {
		if nums[i] != i+1 {
			return i + 1
		}
	}

	// If all positions 1 to n are filled, answer is n + 1
	return n + 1
}

func main() {
	// Test cases
	testCases := []struct {
		input    []int
		expected int
	}{
		{[]int{1, 2, 0}, 3},
		{[]int{3, 4, -1, 1}, 2},
		{[]int{7, 8, 9, 11, 12}, 1},
		{[]int{1}, 2},
		{[]int{2}, 1},
		{[]int{1, 2, 3}, 4},
	}

	for i, tc := range testCases {
		// Make a copy since the function modifies the input
		input := make([]int, len(tc.input))
		copy(input, tc.input)

		result := firstMissingPositive(input)
		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %d, got %d\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
