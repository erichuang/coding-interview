/*
Partition Labels - Greedy Algorithm

Problem: Partition a string into as many parts as possible so that each letter
appears in at most one part.

Approach:
1. Find the last occurrence of each character
2. Use greedy approach to extend partitions as needed
3. When we reach the end of current partition, start a new one

Time Complexity: O(n) - Two passes through the string
Space Complexity: O(1) - Fixed size array for lowercase letters
*/

package main

import "fmt"

// partitionLabels partitions string into maximum number of parts where each
// letter appears in at most one part
func partitionLabels(s string) []int {
	// Find last occurrence of each character
	lastOccurrence := make(map[byte]int)
	for i := 0; i < len(s); i++ {
		lastOccurrence[s[i]] = i
	}

	result := []int{}
	start := 0
	end := 0

	for i := 0; i < len(s); i++ {
		// Extend current partition to include last occurrence of current character
		if lastOccurrence[s[i]] > end {
			end = lastOccurrence[s[i]]
		}

		// If we've reached the end of current partition, finalize it
		if i == end {
			result = append(result, end-start+1)
			start = i + 1
		}
	}

	return result
}

// partitionLabelsOptimized uses array instead of map for character mapping
func partitionLabelsOptimized(s string) []int {
	// Use array for last occurrence (26 lowercase letters)
	lastOccurrence := [26]int{}

	// Find last occurrence of each character
	for i := 0; i < len(s); i++ {
		lastOccurrence[s[i]-'a'] = i
	}

	result := []int{}
	start := 0
	end := 0

	for i := 0; i < len(s); i++ {
		// Extend current partition to include last occurrence of current character
		charLastPos := lastOccurrence[s[i]-'a']
		if charLastPos > end {
			end = charLastPos
		}

		// If we've reached the end of current partition, finalize it
		if i == end {
			result = append(result, end-start+1)
			start = i + 1
		}
	}

	return result
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Alternative implementation using max function
func partitionLabelsWithMax(s string) []int {
	lastOccurrence := [26]int{}

	for i := 0; i < len(s); i++ {
		lastOccurrence[s[i]-'a'] = i
	}

	result := []int{}
	start := 0
	end := 0

	for i := 0; i < len(s); i++ {
		end = max(end, lastOccurrence[s[i]-'a'])

		if i == end {
			result = append(result, end-start+1)
			start = i + 1
		}
	}

	return result
}

// Test cases
func testPartitionLabels() {
	testCases := []struct {
		input    string
		expected []int
	}{
		{"ababcbacadefegdehijhklij", []int{9, 7, 8}},
		{"eccbbbbdec", []int{10}},
		{"a", []int{1}},
		{"ab", []int{1, 1}},
		{"abcabc", []int{6}},
		{"abcdef", []int{1, 1, 1, 1, 1, 1}},
	}

	for _, tc := range testCases {
		result1 := partitionLabels(tc.input)
		result2 := partitionLabelsOptimized(tc.input)
		result3 := partitionLabelsWithMax(tc.input)

		fmt.Printf("Input: '%s'\n", tc.input)
		fmt.Printf("Expected: %v\n", tc.expected)
		fmt.Printf("Got (map): %v\n", result1)
		fmt.Printf("Got (array): %v\n", result2)
		fmt.Printf("Got (max): %v\n", result3)

		pass := slicesEqual(result1, tc.expected) &&
			slicesEqual(result2, tc.expected) &&
			slicesEqual(result3, tc.expected)
		fmt.Printf("Pass: %t\n\n", pass)
	}
}

// slicesEqual checks if two slices are equal
func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	testPartitionLabels()
}
