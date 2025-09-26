package main

import (
	"fmt"
	"reflect"
	"sort"
)

// combinationSum finds all unique combinations that sum to target.
// Time Complexity: O(N^(T/M)) where N is candidates length, T is target, M is minimal value
// Space Complexity: O(T/M) for recursion depth
func combinationSum(candidates []int, target int) [][]int {
	var result [][]int
	sort.Ints(candidates) // Sort for optimization

	var backtrack func(start int, currentCombination []int, remainingTarget int)
	backtrack = func(start int, currentCombination []int, remainingTarget int) {
		// Base case: target reached
		if remainingTarget == 0 {
			// Make a copy of current combination
			combination := make([]int, len(currentCombination))
			copy(combination, currentCombination)
			result = append(result, combination)
			return
		}

		// Try each candidate starting from start index
		for i := start; i < len(candidates); i++ {
			candidate := candidates[i]

			// If candidate is larger than remaining target, no need to continue
			if candidate > remainingTarget {
				break
			}

			// Include current candidate
			currentCombination = append(currentCombination, candidate)

			// Recursively search with same start index (can reuse same number)
			backtrack(i, currentCombination, remainingTarget-candidate)

			// Backtrack: remove current candidate
			currentCombination = currentCombination[:len(currentCombination)-1]
		}
	}

	backtrack(0, []int{}, target)
	return result
}

func main() {
	type testCase struct {
		candidates []int
		target     int
	}

	testCases := []testCase{
		{[]int{2, 3, 6, 7}, 7},
		{[]int{2, 3, 5}, 8},
		{[]int{2}, 1},
		{[]int{1}, 1},
		{[]int{1}, 2},
		{[]int{2, 3, 4, 7}, 7},
		{[]int{8, 7, 4, 3}, 11},
	}

	expected := [][][]int{
		{{2, 2, 3}, {7}},
		{{2, 2, 2, 2}, {2, 3, 3}, {3, 5}},
		{},
		{{1}},
		{{1, 1}},
		{{3, 4}, {7}},
		{{3, 4, 4}, {3, 8}, {4, 7}},
	}

	fmt.Println("Testing combinationSum function:")
	fmt.Println("================================")

	for i, tc := range testCases {
		result := combinationSum(tc.candidates, tc.target)

		// Sort for comparison (order may vary)
		for j := range result {
			sort.Ints(result[j])
		}
		for j := range expected[i] {
			sort.Ints(expected[i][j])
		}

		sort.Slice(result, func(a, b int) bool {
			if len(result[a]) != len(result[b]) {
				return len(result[a]) < len(result[b])
			}
			for k := 0; k < len(result[a]); k++ {
				if result[a][k] != result[b][k] {
					return result[a][k] < result[b][k]
				}
			}
			return false
		})

		sort.Slice(expected[i], func(a, b int) bool {
			if len(expected[i][a]) != len(expected[i][b]) {
				return len(expected[i][a]) < len(expected[i][b])
			}
			for k := 0; k < len(expected[i][a]); k++ {
				if expected[i][a][k] != expected[i][b][k] {
					return expected[i][a][k] < expected[i][b][k]
				}
			}
			return false
		})

		status := "✓"
		if !reflect.DeepEqual(result, expected[i]) {
			status = "✗"
		}

		fmt.Printf("Test %d: %s\n", i+1, status)
		fmt.Printf("  Input:    candidates = %v, target = %d\n", tc.candidates, tc.target)
		fmt.Printf("  Output:   %v\n", result)
		fmt.Printf("  Expected: %v\n", expected[i])
		fmt.Println()
	}
}
