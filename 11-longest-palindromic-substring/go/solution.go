package main

import "fmt"

// longestPalindrome finds the longest palindromic substring.
// Time Complexity: O(n²)
// Space Complexity: O(1)
func longestPalindrome(s string) string {
	if len(s) == 0 {
		return ""
	}

	start := 0
	maxLen := 1

	expandAroundCenter := func(left, right int) int {
		for left >= 0 && right < len(s) && s[left] == s[right] {
			left--
			right++
		}
		return right - left - 1
	}

	for i := 0; i < len(s); i++ {
		// Check for odd-length palindromes (center is at i)
		len1 := expandAroundCenter(i, i)

		// Check for even-length palindromes (center is between i and i+1)
		len2 := expandAroundCenter(i, i+1)

		// Get the maximum length from both cases
		currMax := len1
		if len2 > len1 {
			currMax = len2
		}

		if currMax > maxLen {
			maxLen = currMax
			start = i - (currMax-1)/2
		}
	}

	return s[start : start+maxLen]
}

func main() {
	// Test cases
	testCases := []struct {
		input    string
		expected []string // Multiple valid answers possible
	}{
		{"babad", []string{"bab", "aba"}},
		{"cbbd", []string{"bb"}},
		{"a", []string{"a"}},
		{"ac", []string{"a", "c"}},
	}

	for i, tc := range testCases {
		result := longestPalindrome(tc.input)
		valid := false
		for _, expected := range tc.expected {
			if result == expected {
				valid = true
				break
			}
		}
		if !valid {
			fmt.Printf("Test case %d failed: expected one of %v, got %s\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
