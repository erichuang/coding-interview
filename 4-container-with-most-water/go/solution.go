package main

import "fmt"

// maxArea finds the maximum area of water that can be contained.
// Time Complexity: O(n)
// Space Complexity: O(1)
func maxArea(height []int) int {
	left, right := 0, len(height)-1
	maxWater := 0

	for left < right {
		// Calculate current area
		width := right - left
		currentHeight := min(height[left], height[right])
		currentArea := width * currentHeight

		if currentArea > maxWater {
			maxWater = currentArea
		}

		// Move the pointer with smaller height
		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}

	return maxWater
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	// Test cases
	testCases := []struct {
		height   []int
		expected int
	}{
		{[]int{1, 8, 6, 2, 5, 4, 8, 3, 7}, 49},
		{[]int{1, 1}, 1},
		{[]int{4, 3, 2, 1, 4}, 16},
		{[]int{1, 2, 1}, 2},
	}

	for i, tc := range testCases {
		result := maxArea(tc.height)
		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %d, got %d\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
