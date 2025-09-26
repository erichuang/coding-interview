package main

import "fmt"

// searchMatrix searches for a target value in a 2D matrix with sorted properties.
// Time Complexity: O(log(m*n))
// Space Complexity: O(1)
func searchMatrix(matrix [][]int, target int) bool {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return false
	}

	m, n := len(matrix), len(matrix[0])
	left, right := 0, m*n-1

	for left <= right {
		mid := left + (right-left)/2

		// Convert 1D index to 2D coordinates
		row := mid / n
		col := mid % n
		midVal := matrix[row][col]

		if midVal == target {
			return true
		} else if midVal < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return false
}

func main() {
	// Test cases
	testCases := []struct {
		matrix   [][]int
		target   int
		expected bool
	}{
		{[][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}, 3, true},
		{[][]int{{1, 3, 5, 7}, {10, 11, 16, 20}, {23, 30, 34, 60}}, 13, false},
		{[][]int{{1}}, 1, true},
		{[][]int{{1}}, 0, false},
		{[][]int{{1, 3}}, 1, true},
		{[][]int{{1, 3}}, 3, true},
		{[][]int{{1, 3}}, 2, false},
		{[][]int{{1}, {3}}, 3, true},
	}

	for i, tc := range testCases {
		result := searchMatrix(tc.matrix, tc.target)
		status := "✓"
		if result != tc.expected {
			status = "✗"
		}
		fmt.Printf("Test %d: %s searchMatrix(%v, %d) = %t, expected %t\n",
			i+1, status, tc.matrix, tc.target, result, tc.expected)
	}
}
