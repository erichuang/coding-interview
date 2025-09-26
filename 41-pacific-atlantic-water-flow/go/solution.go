package main

import (
	"fmt"
	"reflect"
	"sort"
)

// pacificAtlantic finds cells where rainwater can flow to both Pacific and Atlantic oceans.
// Uses DFS from ocean borders to find all reachable cells, then finds intersection.
// Time Complexity: O(m × n) where m, n are matrix dimensions
// Space Complexity: O(m × n) for visited arrays and recursion stack
func pacificAtlantic(heights [][]int) [][]int {
	if len(heights) == 0 || len(heights[0]) == 0 {
		return [][]int{}
	}

	rows, cols := len(heights), len(heights[0])

	// Visited maps for each ocean
	pacificVisited := make(map[[2]int]bool)
	atlanticVisited := make(map[[2]int]bool)

	var dfs func(r, c int, visited map[[2]int]bool, prevHeight int)
	dfs = func(r, c int, visited map[[2]int]bool, prevHeight int) {
		// Check bounds and conditions
		if r < 0 || r >= rows || c < 0 || c >= cols ||
			visited[[2]int{r, c}] || heights[r][c] < prevHeight {
			return
		}

		// Mark as visited for this ocean
		visited[[2]int{r, c}] = true

		// Explore all 4 directions
		currentHeight := heights[r][c]
		dfs(r+1, c, visited, currentHeight)
		dfs(r-1, c, visited, currentHeight)
		dfs(r, c+1, visited, currentHeight)
		dfs(r, c-1, visited, currentHeight)
	}

	// DFS from Pacific Ocean (top and left borders)
	for c := 0; c < cols; c++ {
		dfs(0, c, pacificVisited, 0) // Top border
	}
	for r := 0; r < rows; r++ {
		dfs(r, 0, pacificVisited, 0) // Left border
	}

	// DFS from Atlantic Ocean (bottom and right borders)
	for c := 0; c < cols; c++ {
		dfs(rows-1, c, atlanticVisited, 0) // Bottom border
	}
	for r := 0; r < rows; r++ {
		dfs(r, cols-1, atlanticVisited, 0) // Right border
	}

	// Find intersection - cells reachable from both oceans
	var result [][]int
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			pos := [2]int{r, c}
			if pacificVisited[pos] && atlanticVisited[pos] {
				result = append(result, []int{r, c})
			}
		}
	}

	return result
}

// pacificAtlanticOptimized uses boolean arrays instead of maps for better performance.
func pacificAtlanticOptimized(heights [][]int) [][]int {
	if len(heights) == 0 || len(heights[0]) == 0 {
		return [][]int{}
	}

	rows, cols := len(heights), len(heights[0])

	// Boolean arrays for tracking reachability
	pacific := make([][]bool, rows)
	atlantic := make([][]bool, rows)
	for i := 0; i < rows; i++ {
		pacific[i] = make([]bool, cols)
		atlantic[i] = make([]bool, cols)
	}

	var dfs func(r, c int, ocean [][]bool, prevHeight int)
	dfs = func(r, c int, ocean [][]bool, prevHeight int) {
		if r < 0 || r >= rows || c < 0 || c >= cols ||
			ocean[r][c] || heights[r][c] < prevHeight {
			return
		}

		ocean[r][c] = true
		currentHeight := heights[r][c]

		// Explore neighbors using direction array
		directions := [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
		for _, dir := range directions {
			dfs(r+dir[0], c+dir[1], ocean, currentHeight)
		}
	}

	// Start DFS from borders
	for i := 0; i < rows; i++ {
		dfs(i, 0, pacific, 0)       // Left border -> Pacific
		dfs(i, cols-1, atlantic, 0) // Right border -> Atlantic
	}

	for j := 0; j < cols; j++ {
		dfs(0, j, pacific, 0)       // Top border -> Pacific
		dfs(rows-1, j, atlantic, 0) // Bottom border -> Atlantic
	}

	// Collect results
	var result [][]int
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if pacific[r][c] && atlantic[r][c] {
				result = append(result, []int{r, c})
			}
		}
	}

	return result
}

func main() {
	testCases := []struct {
		heights  [][]int
		expected [][]int
	}{
		{
			[][]int{
				{1, 2, 2, 3, 5},
				{3, 2, 3, 4, 4},
				{2, 4, 5, 3, 1},
				{6, 7, 1, 4, 5},
				{5, 1, 1, 2, 4},
			},
			[][]int{{0, 4}, {1, 3}, {1, 4}, {2, 2}, {3, 0}, {3, 1}, {4, 0}},
		},
		{
			[][]int{{1}},
			[][]int{{0, 0}},
		},
		{
			[][]int{
				{2, 1},
				{1, 2},
			},
			[][]int{{0, 0}, {0, 1}, {1, 0}, {1, 1}},
		},
	}

	for i, tc := range testCases {
		result1 := pacificAtlantic(tc.heights)
		result2 := pacificAtlanticOptimized(tc.heights)

		// Sort results for comparison
		sort.Slice(result1, func(i, j int) bool {
			if result1[i][0] == result1[j][0] {
				return result1[i][1] < result1[j][1]
			}
			return result1[i][0] < result1[j][0]
		})

		sort.Slice(result2, func(i, j int) bool {
			if result2[i][0] == result2[j][0] {
				return result2[i][1] < result2[j][1]
			}
			return result2[i][0] < result2[j][0]
		})

		sort.Slice(tc.expected, func(i, j int) bool {
			if tc.expected[i][0] == tc.expected[j][0] {
				return tc.expected[i][1] < tc.expected[j][1]
			}
			return tc.expected[i][0] < tc.expected[j][0]
		})

		fmt.Printf("Test %d:\n", i+1)
		fmt.Printf("Map Result: %v\n", result1)
		fmt.Printf("Array Result: %v\n", result2)
		fmt.Printf("Expected: %v\n", tc.expected)

		if !reflect.DeepEqual(result1, tc.expected) || !reflect.DeepEqual(result2, tc.expected) {
			fmt.Println("❌ Failed")
		} else {
			fmt.Println("✓ Passed")
		}
		fmt.Println()
	}
}
