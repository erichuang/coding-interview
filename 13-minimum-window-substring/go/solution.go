package main

import (
	"fmt"
	"math"
)

// minWindow finds the minimum window substring containing all characters of t.
// Time Complexity: O(m + n)
// Space Complexity: O(m + n)
func minWindow(s string, t string) string {
	if len(s) == 0 || len(t) == 0 || len(s) < len(t) {
		return ""
	}

	// Count characters in t
	dictT := make(map[byte]int)
	for i := 0; i < len(t); i++ {
		dictT[t[i]]++
	}
	required := len(dictT)

	// Sliding window
	left, right := 0, 0
	formed := 0 // Number of unique characters in current window with desired frequency

	windowCounts := make(map[byte]int)

	// Answer tuple (window length, left, right)
	ans := []int{int(math.Inf(1)), 0, 0}

	for right < len(s) {
		// Add character from the right to window
		character := s[right]
		windowCounts[character]++

		// If frequency of current character added equals to the desired count in t
		if count, exists := dictT[character]; exists && windowCounts[character] == count {
			formed++
		}

		// Try to contract the window till it ceases to be 'desirable'
		for left <= right && formed == required {
			character = s[left]

			// Save the smallest window
			if right-left+1 < ans[0] {
				ans[0] = right - left + 1
				ans[1] = left
				ans[2] = right
			}

			// Character at position left is no longer part of the window
			windowCounts[character]--
			if count, exists := dictT[character]; exists && windowCounts[character] < count {
				formed--
			}

			// Move left pointer ahead for next iteration
			left++
		}

		// Keep expanding the window
		right++
	}

	if ans[0] == int(math.Inf(1)) {
		return ""
	}
	return s[ans[1] : ans[2]+1]
}

func main() {
	// Test cases
	testCases := []struct {
		s        string
		t        string
		expected string
	}{
		{"ADOBECODEBANC", "ABC", "BANC"},
		{"a", "a", "a"},
		{"a", "aa", ""},
		{"ab", "b", "b"},
	}

	for i, tc := range testCases {
		result := minWindow(tc.s, tc.t)
		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %s, got %s\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
