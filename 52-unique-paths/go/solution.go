package main

import "fmt"

// uniquePaths calculates number of unique paths from top-left to bottom-right in m x n grid.
// Robot can only move down or right.
// Time Complexity: O(m * n)
// Space Complexity: O(m * n)
func uniquePaths(m int, n int) int {
	// Create DP table
	dp := make([][]int, m)
	for i := range dp {
		dp[i] = make([]int, n)
		dp[i][0] = 1 // First column: only one way to reach
	}

	// First row: only one way to reach
	for j := 0; j < n; j++ {
		dp[0][j] = 1
	}

	// Fill the DP table
	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			dp[i][j] = dp[i-1][j] + dp[i][j-1]
		}
	}

	return dp[m-1][n-1]
}

// uniquePathsOptimized is a space-optimized version using 1D array.
// Time Complexity: O(m * n)
// Space Complexity: O(n)
func uniquePathsOptimized(m int, n int) int {
	// Use 1D array to store current row
	dp := make([]int, n)
	for j := 0; j < n; j++ {
		dp[j] = 1
	}

	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			dp[j] += dp[j-1]
		}
	}

	return dp[n-1]
}

// uniquePathsMath is mathematical solution using combinatorics.
// We need to make (m-1) down moves and (n-1) right moves.
// Total moves = (m-1) + (n-1) = m + n - 2
// Choose (m-1) positions for down moves = C(m+n-2, m-1)
// Time Complexity: O(min(m, n))
// Space Complexity: O(1)
func uniquePathsMath(m int, n int) int {
	totalMoves := m + n - 2
	movesDown := m - 1
	movesRight := n - 1

	// Choose the smaller one to minimize calculations
	k := movesDown
	if movesRight < movesDown {
		k = movesRight
	}

	result := 1
	// Calculate C(totalMoves, k) = totalMoves! / (k! * (totalMoves-k)!)
	// We calculate it as: (totalMoves * (totalMoves-1) * ... * (totalMoves-k+1)) / (k!)
	for i := 0; i < k; i++ {
		result = result * (totalMoves - i) / (i + 1)
	}

	return result
}

func main() {
	testCases := []struct {
		m        int
		n        int
		expected int
	}{
		{3, 7, 28},
		{3, 2, 3},
		{1, 1, 1},
		{1, 10, 1},
		{10, 1, 1},
		{3, 3, 6},
	}

	for _, tc := range testCases {
		result1 := uniquePaths(tc.m, tc.n)
		result2 := uniquePathsOptimized(tc.m, tc.n)
		result3 := uniquePathsMath(tc.m, tc.n)

		fmt.Printf("uniquePaths(%d, %d)\n", tc.m, tc.n)
		fmt.Printf("  DP 2D: %d\n", result1)
		fmt.Printf("  DP 1D: %d\n", result2)
		fmt.Printf("  Math:  %d\n", result3)
		fmt.Printf("  Expected: %d\n", tc.expected)

		if result1 != tc.expected {
			fmt.Printf("❌ DP 2D failed: expected %d, got %d\n", tc.expected, result1)
			return
		}
		if result2 != tc.expected {
			fmt.Printf("❌ DP 1D failed: expected %d, got %d\n", tc.expected, result2)
			return
		}
		if result3 != tc.expected {
			fmt.Printf("❌ Math failed: expected %d, got %d\n", tc.expected, result3)
			return
		}
		fmt.Println("✅ All approaches passed")
	}

	fmt.Println("All test cases passed!")
}
