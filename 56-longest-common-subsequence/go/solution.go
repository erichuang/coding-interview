package main

import "fmt"

// longestCommonSubsequence finds length of longest common subsequence between two strings.
// Time Complexity: O(m * n)
// Space Complexity: O(m * n)
func longestCommonSubsequence(text1 string, text2 string) int {
	m, n := len(text1), len(text2)
	
	// Create DP table
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	
	// Fill DP table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if text1[i-1] == text2[j-1] {
				dp[i][j] = 1 + dp[i-1][j-1]
			} else {
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}
	
	return dp[m][n]
}

// lcsOptimized is space-optimized version using only two rows.
// Time Complexity: O(m * n)
// Space Complexity: O(min(m, n))
func lcsOptimized(text1 string, text2 string) int {
	// Ensure text1 is the shorter string
	if len(text1) > len(text2) {
		text1, text2 = text2, text1
	}
	
	m, n := len(text1), len(text2)
	prev := make([]int, m+1)
	curr := make([]int, m+1)
	
	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			if text2[i-1] == text1[j-1] {
				curr[j] = 1 + prev[j-1]
			} else {
				curr[j] = max(prev[j], curr[j-1])
			}
		}
		prev, curr = curr, prev
	}
	
	return prev[m]
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	testCases := []struct {
		text1    string
		text2    string
		expected int
	}{
		{"abcde", "ace", 3},
		{"abc", "abc", 3},
		{"abc", "def", 0},
		{"", "", 0},
		{"a", "a", 1},
		{"abcd", "acbd", 3},
	}
	
	for _, tc := range testCases {
		result1 := longestCommonSubsequence(tc.text1, tc.text2)
		result2 := lcsOptimized(tc.text1, tc.text2)
		
		fmt.Printf("LCS('%s', '%s') = %d, optimized = %d, expected = %d\n", 
			tc.text1, tc.text2, result1, result2, tc.expected)
		
		if result1 != tc.expected || result2 != tc.expected {
			fmt.Printf("❌ Failed\n")
			return
		}
		fmt.Println("✅ Passed")
	}
}