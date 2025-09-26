package main

import (
	"fmt"
)

// Stack-based solution (optimal)
func largestRectangleArea(heights []int) int {
	stack := []int{} // Stack to store indices
	maxArea := 0

	for i := 0; i < len(heights); i++ {
		// While stack is not empty and current height is smaller than stack top
		for len(stack) > 0 && heights[i] < heights[stack[len(stack)-1]] {
			// Pop the top and calculate area with popped height
			height := heights[stack[len(stack)-1]]
			stack = stack[:len(stack)-1]

			// Width is current index minus the index after the new top of stack
			width := i
			if len(stack) > 0 {
				width = i - stack[len(stack)-1] - 1
			}

			area := height * width
			if area > maxArea {
				maxArea = area
			}
		}

		stack = append(stack, i)
	}

	// Process remaining bars in stack
	for len(stack) > 0 {
		height := heights[stack[len(stack)-1]]
		stack = stack[:len(stack)-1]

		width := len(heights)
		if len(stack) > 0 {
			width = len(heights) - stack[len(stack)-1] - 1
		}

		area := height * width
		if area > maxArea {
			maxArea = area
		}
	}

	return maxArea
}

// Brute force solution
func largestRectangleAreaBruteForce(heights []int) int {
	maxArea := 0
	n := len(heights)

	for i := 0; i < n; i++ {
		// Find the leftmost and rightmost positions where height >= heights[i]
		left := i
		right := i

		// Expand left
		for left > 0 && heights[left-1] >= heights[i] {
			left--
		}

		// Expand right
		for right < n-1 && heights[right+1] >= heights[i] {
			right++
		}

		// Calculate area with heights[i] as the minimum height
		width := right - left + 1
		area := heights[i] * width
		if area > maxArea {
			maxArea = area
		}
	}

	return maxArea
}

// Divide and conquer solution
func largestRectangleAreaDivideConquer(heights []int) int {
	return divideConquer(heights, 0, len(heights)-1)
}

func divideConquer(heights []int, left, right int) int {
	if left > right {
		return 0
	}

	// Find the index of minimum height
	minIdx := left
	for i := left + 1; i <= right; i++ {
		if heights[i] < heights[minIdx] {
			minIdx = i
		}
	}

	// Calculate area with minimum height spanning the entire range
	areaWithMin := heights[minIdx] * (right - left + 1)

	// Recursively find max area in left and right subarrays
	leftArea := divideConquer(heights, left, minIdx-1)
	rightArea := divideConquer(heights, minIdx+1, right)

	return max(areaWithMin, max(leftArea, rightArea))
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Test functions
func testLargestRectangle() {
	fmt.Println("Testing Largest Rectangle in Histogram:")

	testCases := []struct {
		heights  []int
		expected int
	}{
		{[]int{2, 1, 5, 6, 2, 3}, 10},
		{[]int{2, 4}, 4},
		{[]int{1, 1}, 2},
		{[]int{6, 2, 5, 4, 5, 1, 6}, 12},
		{[]int{1}, 1},
		{[]int{0}, 0},
		{[]int{2, 1, 2}, 3},
		{[]int{5, 4, 1, 2}, 8},
	}

	for i, tc := range testCases {
		result1 := largestRectangleArea(tc.heights)
		result2 := largestRectangleAreaBruteForce(tc.heights)
		result3 := largestRectangleAreaDivideConquer(tc.heights)

		fmt.Printf("Test %d: heights = %v\n", i+1, tc.heights)
		fmt.Printf("  Expected: %d\n", tc.expected)
		fmt.Printf("  Stack solution: %d\n", result1)
		fmt.Printf("  Brute force: %d\n", result2)
		fmt.Printf("  Divide & conquer: %d\n", result3)
		fmt.Printf("  All correct: %t\n\n", result1 == tc.expected && result2 == tc.expected && result3 == tc.expected)
	}
}

func testEdgeCases() {
	fmt.Println("Testing edge cases:")

	// Empty-like cases
	result1 := largestRectangleArea([]int{0, 0, 0})
	fmt.Printf("All zeros: %d (expected: 0)\n", result1)

	// Single element
	result2 := largestRectangleArea([]int{5})
	fmt.Printf("Single element: %d (expected: 5)\n", result2)

	// All same height
	result3 := largestRectangleArea([]int{3, 3, 3, 3})
	fmt.Printf("All same height: %d (expected: 12)\n", result3)

	// Decreasing heights
	result4 := largestRectangleArea([]int{5, 4, 3, 2, 1})
	fmt.Printf("Decreasing: %d (expected: 9)\n", result4)

	// Increasing heights
	result5 := largestRectangleArea([]int{1, 2, 3, 4, 5})
	fmt.Printf("Increasing: %d (expected: 9)\n", result5)

	fmt.Println("All edge cases completed!")
}

func main() {
	testLargestRectangle()
	testEdgeCases()
}
