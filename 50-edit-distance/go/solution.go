package main

import "fmt"

// minDistance calculates the minimum edit distance between two strings.
// Time Complexity: O(m * n)
// Space Complexity: O(m * n)
func minDistance(word1 string, word2 string) int {
	m, n := len(word1), len(word2)

	// Create DP table
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Initialize base cases
	for i := 0; i <= m; i++ {
		dp[i][0] = i // Delete i characters
	}
	for j := 0; j <= n; j++ {
		dp[0][j] = j // Insert j characters
	}

	// Fill DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if word1[i-1] == word2[j-1] {
				// Characters match, no operation needed
				dp[i][j] = dp[i-1][j-1]
			} else {
				// Take minimum of three operations
				dp[i][j] = 1 + min(
					dp[i-1][j],   // Delete
					dp[i][j-1],   // Insert
					dp[i-1][j-1], // Replace
				)
			}
		}
	}

	return dp[m][n]
}

// minDistanceOptimized is a space-optimized version using only two rows.
// Time Complexity: O(m * n)
// Space Complexity: O(min(m, n))
func minDistanceOptimized(word1 string, word2 string) int {
	m, n := len(word1), len(word2)

	// Ensure word2 is the shorter string for space optimization
	if m < n {
		word1, word2 = word2, word1
		m, n = n, m
	}

	// Use only two rows
	prev := make([]int, n+1)
	curr := make([]int, n+1)

	// Initialize first row
	for j := 0; j <= n; j++ {
		prev[j] = j
	}

	for i := 1; i <= m; i++ {
		curr[0] = i
		for j := 1; j <= n; j++ {
			if word1[i-1] == word2[j-1] {
				curr[j] = prev[j-1]
			} else {
				curr[j] = 1 + min(prev[j], curr[j-1], prev[j-1])
			}
		}
		prev, curr = curr, prev
	}

	return prev[n]
}

// min returns the minimum of three integers
func min(a, b, c int) int {
	if a <= b && a <= c {
		return a
	}
	if b <= c {
		return b
	}
	return c
}

func main() {
	testCases := []struct {
		word1    string
		word2    string
		expected int
	}{
		{"horse", "ros", 3},
		{"intention", "execution", 5},
		{"", "abc", 3},
		{"abc", "", 3},
		{"", "", 0},
		{"same", "same", 0},
	}

	for _, tc := range testCases {
		result := minDistance(tc.word1, tc.word2)
		resultOpt := minDistanceOptimized(tc.word1, tc.word2)

		fmt.Printf("minDistance('%s', '%s') = %d, expected = %d\n",
			tc.word1, tc.word2, result, tc.expected)
		fmt.Printf("minDistanceOptimized('%s', '%s') = %d\n",
			tc.word1, tc.word2, resultOpt)

		if result != tc.expected {
			fmt.Printf("❌ Failed: expected %d, got %d\n", tc.expected, result)
			return
		}
		if resultOpt != tc.expected {
			fmt.Printf("❌ Failed optimized: expected %d, got %d\n", tc.expected, resultOpt)
			return
		}
		fmt.Println("✅ Passed")
	}

	fmt.Println("All test cases passed!")
}
