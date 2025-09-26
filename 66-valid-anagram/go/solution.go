package main

import (
	"fmt"
	"sort"
)

// isAnagram checks if two strings are anagrams using character frequency count.
// Time Complexity: O(n)
// Space Complexity: O(k) where k is number of unique characters
func isAnagram(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	charCount := make(map[rune]int)

	// Count characters in s
	for _, char := range s {
		charCount[char]++
	}

	// Subtract characters in t
	for _, char := range t {
		if count, exists := charCount[char]; !exists || count == 0 {
			return false
		}
		charCount[char]--
		if charCount[char] == 0 {
			delete(charCount, char)
		}
	}

	// Map should be empty if strings are anagrams
	return len(charCount) == 0
}

// isAnagramSorting checks if two strings are anagrams using sorting approach.
// Time Complexity: O(n log n)
// Space Complexity: O(n) for converting string to slice
func isAnagramSorting(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sRunes := []rune(s)
	tRunes := []rune(t)

	sort.Slice(sRunes, func(i, j int) bool { return sRunes[i] < sRunes[j] })
	sort.Slice(tRunes, func(i, j int) bool { return tRunes[i] < tRunes[j] })

	return string(sRunes) == string(tRunes)
}

// isAnagramArray checks if two strings are anagrams using character array approach.
// Time Complexity: O(n)
// Space Complexity: O(1) - Fixed size array for 26 letters
func isAnagramArray(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	// Count frequency of each character (a-z)
	var charCount [26]int

	for i := 0; i < len(s); i++ {
		charCount[s[i]-'a']++
		charCount[t[i]-'a']--
	}

	// All counts should be zero if strings are anagrams
	for _, count := range charCount {
		if count != 0 {
			return false
		}
	}

	return true
}

func main() {
	// Test cases
	testCases := []struct {
		s        string
		t        string
		expected bool
	}{
		{"anagram", "nagaram", true},
		{"rat", "car", false},
		{"listen", "silent", true},
		{"hello", "bello", false},
		{"", "", true},
		{"a", "b", false},
		{"ab", "ba", true},
		{"abc", "def", false},
	}

	for i, tc := range testCases {
		result1 := isAnagram(tc.s, tc.t)
		result2 := isAnagramSorting(tc.s, tc.t)
		result3 := isAnagramArray(tc.s, tc.t)

		status1 := "✓"
		if result1 != tc.expected {
			status1 = "✗"
		}

		status2 := "✓"
		if result2 != tc.expected {
			status2 = "✗"
		}

		status3 := "✓"
		if result3 != tc.expected {
			status3 = "✗"
		}

		fmt.Printf("Test %d: %s map('%s', '%s') = %t\n", i+1, status1, tc.s, tc.t, result1)
		fmt.Printf("         %s sorting('%s', '%s') = %t\n", status2, tc.s, tc.t, result2)
		fmt.Printf("         %s array('%s', '%s') = %t, expected %t\n", status3, tc.s, tc.t, result3, tc.expected)
	}
}
