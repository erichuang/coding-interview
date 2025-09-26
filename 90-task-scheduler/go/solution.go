package main

import (
	"fmt"
)

// leastInterval finds the least number of units of time to finish all tasks.
// Time Complexity: O(m) where m is length of tasks
// Space Complexity: O(1) - Fixed size counter (26 letters)
func leastInterval(tasks []byte, n int) int {
	if n == 0 {
		return len(tasks)
	}

	// Count frequency of each task
	taskCounts := make([]int, 26)
	for _, task := range tasks {
		taskCounts[task-'A']++
	}

	// Find maximum frequency
	maxFreq := 0
	for _, count := range taskCounts {
		if count > maxFreq {
			maxFreq = count
		}
	}

	// Count how many tasks have the maximum frequency
	maxCount := 0
	for _, count := range taskCounts {
		if count == maxFreq {
			maxCount++
		}
	}

	// Calculate minimum time needed
	// The formula: (maxFreq - 1) * (n + 1) + maxCount
	minTime := (maxFreq-1)*(n+1) + maxCount

	// If we have more tasks than the calculated time, return total tasks
	return max(len(tasks), minTime)
}

// leastIntervalSimulation alternative approach using simulation.
// Time Complexity: O(time) - where time is the result
// Space Complexity: O(1) - Fixed size arrays
func leastIntervalSimulation(tasks []byte, n int) int {
	if n == 0 {
		return len(tasks)
	}

	// Count frequency of each task
	taskCounts := make([]int, 26)
	for _, task := range tasks {
		taskCounts[task-'A']++
	}

	time := 0

	for hasRemaining(taskCounts) {
		executed := 0

		// Try to execute tasks for n+1 time units
		for i := 0; i < n+1; i++ {
			if !hasRemaining(taskCounts) {
				break
			}

			// Find the task with highest count
			maxIdx := findMaxCountIndex(taskCounts)
			if maxIdx != -1 {
				taskCounts[maxIdx]--
				executed++
			}
		}

		// Add time for executed tasks
		time += executed

		// If there are still tasks and we didn't fill the entire cycle, add idle time
		if hasRemaining(taskCounts) && executed < n+1 {
			time += (n + 1 - executed)
		}
	}

	return time
}

func hasRemaining(counts []int) bool {
	for _, count := range counts {
		if count > 0 {
			return true
		}
	}
	return false
}

func findMaxCountIndex(counts []int) int {
	maxCount := 0
	maxIdx := -1
	for i, count := range counts {
		if count > maxCount {
			maxCount = count
			maxIdx = i
		}
	}
	return maxIdx
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	type testCase struct {
		tasks []byte
		n     int
	}

	testCases := []testCase{
		{[]byte{'A', 'A', 'A', 'B', 'B', 'B'}, 2},
		{[]byte{'A', 'A', 'A', 'B', 'B', 'B'}, 0},
		{[]byte{'A', 'A', 'A', 'A', 'A', 'A', 'B', 'C', 'D', 'E', 'F', 'G'}, 2},
		{[]byte{'A', 'A', 'A', 'B', 'B', 'B'}, 3},
		{[]byte{'A'}, 2},
		{[]byte{'A', 'B'}, 2},
	}

	expected := []int{8, 6, 16, 10, 1, 2}

	fmt.Println("Testing leastInterval functions:")
	fmt.Println("=================================")

	for i, tc := range testCases {
		// Make copies to avoid modification
		tasks1 := make([]byte, len(tc.tasks))
		tasks2 := make([]byte, len(tc.tasks))
		copy(tasks1, tc.tasks)
		copy(tasks2, tc.tasks)

		result1 := leastInterval(tasks1, tc.n)
		result2 := leastIntervalSimulation(tasks2, tc.n)

		status1 := "✓"
		status2 := "✓"
		if result1 != expected[i] {
			status1 = "✗"
		}
		if result2 != expected[i] {
			status2 = "✗"
		}

		fmt.Printf("Test %d:\n", i+1)
		fmt.Printf("  Tasks:      %c\n", tc.tasks)
		fmt.Printf("  n:          %d\n", tc.n)
		fmt.Printf("  Formula:    %d %s\n", result1, status1)
		fmt.Printf("  Simulation: %d %s\n", result2, status2)
		fmt.Printf("  Expected:   %d\n", expected[i])
		fmt.Println()
	}
}
