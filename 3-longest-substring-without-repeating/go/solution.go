package main

import "fmt"

// lengthOfLongestSubstring finds the length of the longest substring without repeating characters.
// Time Complexity: O(n)
// Space Complexity: O(min(m,n)) where m is character set size
func lengthOfLongestSubstring(s string) int {
	charIndex := make(map[rune]int)
	left := 0
	maxLength := 0

	for right, char := range s {
		if idx, found := charIndex[char]; found && idx >= left {
			// Move left pointer to skip the duplicate
			left = idx + 1
		}

		// Update character position
		charIndex[char] = right

		// Update maximum length
		if currentLength := right - left + 1; currentLength > maxLength {
			maxLength = currentLength
		}
	}

	return maxLength
}

func main() {
	// Test cases
	testCases := []struct {
		input    string
		expected int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
		{"au", 2},
		{"dvdf", 3},
	}

	for i, tc := range testCases {
		result := lengthOfLongestSubstring(tc.input)
		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %d, got %d\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
