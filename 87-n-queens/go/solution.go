package main

import (
	"fmt"
)

// solveNQueens solves the N-Queens puzzle using backtracking.
// Time Complexity: O(n!) - Factorial time due to decreasing choices
// Space Complexity: O(n²) - Board storage and recursion depth
func solveNQueens(n int) [][]string {
	var result [][]string
	board := make([][]rune, n)
	for i := range board {
		board[i] = make([]rune, n)
		for j := range board[i] {
			board[i][j] = '.'
		}
	}

	// Sets to track occupied columns and diagonals
	cols := make(map[int]bool)
	diag1 := make(map[int]bool) // row - col
	diag2 := make(map[int]bool) // row + col

	var backtrack func(row int)
	backtrack = func(row int) {
		// Base case: all queens placed
		if row == n {
			// Convert board to required format
			var solution []string
			for _, boardRow := range board {
				solution = append(solution, string(boardRow))
			}
			result = append(result, solution)
			return
		}

		// Try placing queen in each column of current row
		for col := range n {
			// Check if position is under attack
			if cols[col] || diag1[row-col] || diag2[row+col] {
				continue
			}

			// Place queen
			board[row][col] = 'Q'
			cols[col] = true
			diag1[row-col] = true
			diag2[row+col] = true

			// Recurse to next row
			backtrack(row + 1)

			// Backtrack
			board[row][col] = '.'
			delete(cols, col)
			delete(diag1, row-col)
			delete(diag2, row+col)
		}
	}

	backtrack(0)
	return result
}

func main() {
	testCases := []int{1, 2, 3, 4, 5, 8}
	expectedCounts := []int{1, 0, 0, 2, 10, 92} // Known solution counts

	fmt.Println("Testing solveNQueens function:")
	fmt.Println("==============================")

	for i, n := range testCases {
		solutions := solveNQueens(n)
		count := len(solutions)

		status := "✓"
		if count != expectedCounts[i] {
			status = "✗"
		}

		fmt.Printf("Test %d: %s\n", i+1, status)
		fmt.Printf("  n = %d\n", n)
		fmt.Printf("  Solutions found: %d\n", count)
		fmt.Printf("  Expected count:  %d\n", expectedCounts[i])

		// Show first solution for small n
		if count > 0 && n <= 4 {
			fmt.Println("  First solution:")
			for _, row := range solutions[0] {
				fmt.Printf("    %s\n", row)
			}
		}
		fmt.Println()
	}
}
