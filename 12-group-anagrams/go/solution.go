package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

// groupAnagrams groups anagrams together.
// Time Complexity: O(n * k log k)
// Space Complexity: O(n * k)
func groupAnagrams(strs []string) [][]string {
	anagramMap := make(map[string][]string)

	for _, s := range strs {
		// Sort the string to create a canonical key for anagrams
		chars := strings.Split(s, "")
		sort.Strings(chars)
		sortedStr := strings.Join(chars, "")

		anagramMap[sortedStr] = append(anagramMap[sortedStr], s)
	}

	result := make([][]string, 0, len(anagramMap))
	for _, group := range anagramMap {
		result = append(result, group)
	}

	return result
}

func main() {
	// Test cases
	testCases := []struct {
		input    []string
		expected [][]string
	}{
		{[]string{"eat", "tea", "tan", "ate", "nat", "bat"}, [][]string{{"bat"}, {"nat", "tan"}, {"ate", "eat", "tea"}}},
		{[]string{""}, [][]string{{""}}},
		{[]string{"a"}, [][]string{{"a"}}},
	}

	for i, tc := range testCases {
		result := groupAnagrams(tc.input)

		// Sort each group and the result for comparison
		for j := range result {
			sort.Strings(result[j])
		}
		sort.Slice(result, func(i, j int) bool {
			if len(result[i]) != len(result[j]) {
				return len(result[i]) < len(result[j])
			}
			return strings.Join(result[i], ",") < strings.Join(result[j], ",")
		})

		for j := range tc.expected {
			sort.Strings(tc.expected[j])
		}
		sort.Slice(tc.expected, func(i, j int) bool {
			if len(tc.expected[i]) != len(tc.expected[j]) {
				return len(tc.expected[i]) < len(tc.expected[j])
			}
			return strings.Join(tc.expected[i], ",") < strings.Join(tc.expected[j], ",")
		})

		if !reflect.DeepEqual(result, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
