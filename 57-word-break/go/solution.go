package main

import "fmt"

// wordBreak checks if string can be segmented using dictionary words.
// Time Complexity: O(n² + m × k)
// Space Complexity: O(n + m × k)
func wordBreak(s string, wordDict []string) bool {
	wordSet := make(map[string]bool)
	for _, word := range wordDict {
		wordSet[word] = true
	}
	
	n := len(s)
	dp := make([]bool, n+1)
	dp[0] = true // Empty string can always be segmented
	
	for i := 1; i <= n; i++ {
		for j := 0; j < i; j++ {
			if dp[j] && wordSet[s[j:i]] {
				dp[i] = true
				break
			}
		}
	}
	
	return dp[n]
}

func main() {
	testCases := []struct {
		s        string
		wordDict []string
		expected bool
	}{
		{"leetcode", []string{"leet", "code"}, true},
		{"applepenapple", []string{"apple", "pen"}, true},
		{"catsandog", []string{"cats", "dog", "sand", "and", "cat"}, false},
		{"", []string{}, true},
		{"a", []string{"a"}, true},
	}
	
	for _, tc := range testCases {
		result := wordBreak(tc.s, tc.wordDict)
		fmt.Printf("wordBreak('%s', %v) = %t, expected = %t\n", 
			tc.s, tc.wordDict, result, tc.expected)
		
		if result != tc.expected {
			fmt.Printf("❌ Failed\n")
			return
		}
		fmt.Println("✅ Passed")
	}
}