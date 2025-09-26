package main
package main

import "fmt"

// trap calculates how much rain water can be trapped.
// Time Complexity: O(n)
// Space Complexity: O(1)
func trap(height []int) int {
	if len(height) == 0 {
		return 0
	}

	left, right := 0, len(height)-1
	leftMax, rightMax := 0, 0
	waterTrapped := 0

	for left < right {
		if height[left] < height[right] {
			if height[left] >= leftMax {
				leftMax = height[left]
			} else {
				waterTrapped += leftMax - height[left]
			}
			left++
		} else {
			if height[right] >= rightMax {
				rightMax = height[right]
			} else {
				waterTrapped += rightMax - height[right]
			}
			right--
		}
	}

	return waterTrapped
}

func main() {
	// Test cases
	testCases := []struct {
		height   []int
		expected int
	}{
		{[]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, 6},
		{[]int{4, 2, 0, 3, 2, 5}, 9},
		{[]int{1, 2, 3, 4, 5}, 0}, // No water can be trapped
		{[]int{5}, 0},              // Single element
		{[]int{0, 0, 0}, 0},        // All zeros
	}

	for i, tc := range testCases {
		result := trap(tc.height)
		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %d, got %d\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}