package main

import "fmt"

// exist checks if word exists in the board using backtracking.
// Time Complexity: O(m × n × 4^L) where L is word length
// Space Complexity: O(L) for recursion depth
func exist(board [][]byte, word string) bool {
	if len(board) == 0 || len(board[0]) == 0 || len(word) == 0 {
		return false
	}

	m, n := len(board), len(board[0])

	var dfs func(row, col, index int) bool
	dfs = func(row, col, index int) bool {
		// Base case: found complete word
		if index == len(word) {
			return true
		}

		// Check bounds and character match
		if row < 0 || row >= m || col < 0 || col >= n ||
			board[row][col] != word[index] {
			return false
		}

		// Mark as visited by temporarily changing the character
		originalChar := board[row][col]
		board[row][col] = '#' // Use a character not in input

		// Search in 4 directions
		found := dfs(row+1, col, index+1) || // Down
			dfs(row-1, col, index+1) || // Up
			dfs(row, col+1, index+1) || // Right
			dfs(row, col-1, index+1) // Left

		// Backtrack: restore original character
		board[row][col] = originalChar

		return found
	}

	// Try starting from each cell
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if dfs(i, j, 0) {
				return true
			}
		}
	}

	return false
}

func main() {
	type testCase struct {
		board [][]byte
		word  string
	}

	testCases := []testCase{
		{[][]byte{{'A', 'B', 'C', 'E'}, {'S', 'F', 'C', 'S'}, {'A', 'D', 'E', 'E'}}, "ABCCED"},
		{[][]byte{{'A', 'B', 'C', 'E'}, {'S', 'F', 'C', 'S'}, {'A', 'D', 'E', 'E'}}, "SEE"},
		{[][]byte{{'A', 'B', 'C', 'E'}, {'S', 'F', 'C', 'S'}, {'A', 'D', 'E', 'E'}}, "ABCB"},
		{[][]byte{{'A'}}, "A"},
		{[][]byte{{'A', 'B'}, {'C', 'D'}}, "ACDB"},
		{[][]byte{{'C', 'A', 'A'}, {'A', 'A', 'A'}, {'B', 'C', 'D'}}, "AAB"},
	}

	expected := []bool{true, true, false, true, true, true}

	fmt.Println("Testing exist function:")
	fmt.Println("=======================")

	for i, tc := range testCases {
		// Make a copy to avoid modifying original
		boardCopy := make([][]byte, len(tc.board))
		for j := range tc.board {
			boardCopy[j] = make([]byte, len(tc.board[j]))
			copy(boardCopy[j], tc.board[j])
		}

		result := exist(boardCopy, tc.word)

		status := "✓"
		if result != expected[i] {
			status = "✗"
		}

		fmt.Printf("Test %d: %s\n", i+1, status)
		fmt.Printf("  Board: ")
		for j, row := range tc.board {
			if j == 0 {
				fmt.Printf("[")
			} else {
				fmt.Printf("         ")
			}
			fmt.Printf("%c", row)
			if j == len(tc.board)-1 {
				fmt.Printf("]\n")
			} else {
				fmt.Printf("\n")
			}
		}
		fmt.Printf("  Word:     '%s'\n", tc.word)
		fmt.Printf("  Result:   %v\n", result)
		fmt.Printf("  Expected: %v\n", expected[i])
		fmt.Println()
	}
}
