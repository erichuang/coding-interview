package main

import (
	"fmt"
	"sort"
)

// eraseOverlapIntervals finds minimum number of intervals to remove to make rest non-overlapping.
// Time Complexity: O(n log n) - Sorting dominates
// Space Complexity: O(1) - Only using constant extra space
func eraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	// Sort intervals by their end time (greedy choice)
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][1] < intervals[j][1]
	})

	removals := 0
	lastEnd := intervals[0][1]

	// Start from second interval since first is always kept
	for i := 1; i < len(intervals); i++ {
		start, end := intervals[i][0], intervals[i][1]

		// If current interval overlaps with previous kept interval
		if start < lastEnd {
			removals++
		} else {
			// Keep this interval, update lastEnd
			lastEnd = end
		}
	}

	return removals
}

// eraseOverlapIntervalsSortStart alternative approach: sort by start time and use greedy selection.
// Time Complexity: O(n log n)
// Space Complexity: O(1)
func eraseOverlapIntervalsSortStart(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	// Sort intervals by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	removals := 0
	i := 0

	for i < len(intervals)-1 {
		// If current interval overlaps with next
		if intervals[i][1] > intervals[i+1][0] {
			removals++
			// Remove the interval with later end time
			if intervals[i][1] > intervals[i+1][1] {
				// Keep next interval (remove current by replacing it)
				intervals[i] = intervals[i+1]
			}
			// Skip the next interval (it's been considered)
			i += 2
		} else {
			i++
		}
	}

	return removals
}

func copyIntervals(intervals [][]int) [][]int {
	result := make([][]int, len(intervals))
	for i, interval := range intervals {
		result[i] = make([]int, len(interval))
		copy(result[i], interval)
	}
	return result
}

func main() {
	testCases := [][][]int{
		{{1, 2}, {2, 3}, {3, 4}, {1, 3}},
		{{1, 2}, {1, 2}, {1, 2}},
		{{1, 2}, {2, 3}},
		{{1, 100}, {11, 22}, {1, 11}, {2, 12}},
		{{-52, 31}, {-73, -26}, {82, 97}, {-65, -11}, {-62, -49}, {95, 99}, {58, 95}, {-31, 49}, {66, 98}, {-63, 2}, {30, 47}, {-40, -26}},
	}

	expected := []int{1, 2, 0, 2, 7}

	fmt.Println("Testing eraseOverlapIntervals functions:")
	fmt.Println("========================================")

	for i, intervals := range testCases {
		// Make copies to avoid modifying original
		intervals1 := copyIntervals(intervals)
		intervals2 := copyIntervals(intervals)

		result1 := eraseOverlapIntervals(intervals1)
		result2 := eraseOverlapIntervalsSortStart(intervals2)

		status1 := "✓"
		status2 := "✓"
		if result1 != expected[i] {
			status1 = "✗"
		}
		if result2 != expected[i] {
			status2 = "✗"
		}

		fmt.Printf("Test %d:\n", i+1)
		fmt.Printf("  Intervals:      %v\n", intervals)
		fmt.Printf("  Sort by end:    %d %s\n", result1, status1)
		fmt.Printf("  Sort by start:  %d %s\n", result2, status2)
		fmt.Printf("  Expected:       %d\n", expected[i])
		fmt.Println()
	}
}
