package main

import (
	"fmt"
	"reflect"
	"sort"
)

// merge merges all overlapping intervals.
// Time Complexity: O(n log n)
// Space Complexity: O(1) excluding output array
func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return [][]int{}
	}

	// Sort intervals by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	merged := [][]int{intervals[0]}

	for i := 1; i < len(intervals); i++ {
		current := intervals[i]
		lastMerged := merged[len(merged)-1]

		// Check if current interval overlaps with the last merged interval
		if current[0] <= lastMerged[1] {
			// Merge intervals by updating the end time
			if current[1] > lastMerged[1] {
				lastMerged[1] = current[1]
			}
		} else {
			// No overlap, add current interval to result
			merged = append(merged, current)
		}
	}

	return merged
}

func main() {
	// Test cases
	testCases := []struct {
		intervals [][]int
		expected  [][]int
	}{
		{[][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, [][]int{{1, 6}, {8, 10}, {15, 18}}},
		{[][]int{{1, 4}, {4, 5}}, [][]int{{1, 5}}},
		{[][]int{{1, 4}}, [][]int{{1, 4}}},
		{[][]int{{1, 2}, {3, 4}, {5, 6}}, [][]int{{1, 2}, {3, 4}, {5, 6}}},
	}

	for i, tc := range testCases {
		result := merge(tc.intervals)
		if !reflect.DeepEqual(result, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
