package main

import (
	"fmt"
	"reflect"
)

// solve captures all regions surrounded by 'X'.
// Modifies the board in-place by flipping surrounded 'O's to 'X's.
// Uses DFS to mark all 'O's connected to the border as safe.
// Time Complexity: O(m × n) where m, n are board dimensions
// Space Complexity: O(m × n) for recursion stack in worst case
func solve(board [][]byte) {
	if len(board) == 0 || len(board[0]) == 0 {
		return
	}

	rows, cols := len(board), len(board[0])

	var dfs func(r, c int)
	dfs = func(r, c int) {
		if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != 'O' {
			return
		}

		// Mark as safe (temporarily use '*')
		board[r][c] = '*'

		// Explore all 4 directions
		dfs(r+1, c)
		dfs(r-1, c)
		dfs(r, c+1)
		dfs(r, c-1)
	}

	// Step 1: Mark all border-connected 'O's as safe
	// Check first and last rows
	for c := 0; c < cols; c++ {
		if board[0][c] == 'O' {
			dfs(0, c)
		}
		if board[rows-1][c] == 'O' {
			dfs(rows-1, c)
		}
	}

	// Check first and last columns
	for r := 0; r < rows; r++ {
		if board[r][0] == 'O' {
			dfs(r, 0)
		}
		if board[r][cols-1] == 'O' {
			dfs(r, cols-1)
		}
	}

	// Step 2: Process the entire board
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			switch board[r][c] {
			case 'O':
				// Surrounded 'O' -> flip to 'X'
				board[r][c] = 'X'
			case '*':
				// Safe 'O' -> restore to 'O'
				board[r][c] = 'O'
			}
		}
	}
}

// solveIterative uses BFS to avoid stack overflow for large boards.
// Time Complexity: O(m × n)
// Space Complexity: O(m × n) for queue in worst case
func solveIterative(board [][]byte) {
	if len(board) == 0 || len(board[0]) == 0 {
		return
	}

	rows, cols := len(board), len(board[0])

	bfs := func(startR, startC int) {
		queue := [][]int{{startR, startC}}

		for len(queue) > 0 {
			pos := queue[0]
			queue = queue[1:]
			r, c := pos[0], pos[1]

			if r < 0 || r >= rows || c < 0 || c >= cols || board[r][c] != 'O' {
				continue
			}

			// Mark as safe
			board[r][c] = '*'

			// Add neighbors to queue
			queue = append(queue, []int{r + 1, c}, []int{r - 1, c},
				[]int{r, c + 1}, []int{r, c - 1})
		}
	}

	// Step 1: Mark all border-connected 'O's as safe
	// Check borders
	for c := 0; c < cols; c++ {
		if board[0][c] == 'O' {
			bfs(0, c)
		}
		if board[rows-1][c] == 'O' {
			bfs(rows-1, c)
		}
	}

	for r := 0; r < rows; r++ {
		if board[r][0] == 'O' {
			bfs(r, 0)
		}
		if board[r][cols-1] == 'O' {
			bfs(r, cols-1)
		}
	}

	// Step 2: Process the entire board
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			switch board[r][c] {
			case 'O':
				board[r][c] = 'X'
			case '*':
				board[r][c] = 'O'
			}
		}
	}
}

// Helper function to convert string board to byte board for testing
func stringToByteBoard(strBoard [][]string) [][]byte {
	board := make([][]byte, len(strBoard))
	for i, row := range strBoard {
		board[i] = make([]byte, len(row))
		for j, cell := range row {
			board[i][j] = cell[0]
		}
	}
	return board
}

// Helper function to convert byte board to string board for comparison
func byteToStringBoard(board [][]byte) [][]string {
	result := make([][]string, len(board))
	for i, row := range board {
		result[i] = make([]string, len(row))
		for j, cell := range row {
			result[i][j] = string(cell)
		}
	}
	return result
}

func main() {
	testSolve := func(solveFunc func([][]byte), name string) {
		fmt.Printf("Testing %s:\n", name)

		// Test case 1
		board1 := stringToByteBoard([][]string{
			{"X", "X", "X", "X"},
			{"X", "O", "O", "X"},
			{"X", "X", "O", "X"},
			{"X", "O", "X", "X"},
		})

		expected1 := [][]string{
			{"X", "X", "X", "X"},
			{"X", "X", "X", "X"},
			{"X", "X", "X", "X"},
			{"X", "O", "X", "X"},
		}

		solveFunc(board1)
		result1 := byteToStringBoard(board1)
		if !reflect.DeepEqual(result1, expected1) {
			fmt.Printf("❌ Test 1 failed: got %v, expected %v\n", result1, expected1)
		} else {
			fmt.Println("✓ Test 1 passed")
		}

		// Test case 2
		board2 := stringToByteBoard([][]string{{"X"}})
		expected2 := [][]string{{"X"}}
		solveFunc(board2)
		result2 := byteToStringBoard(board2)
		if !reflect.DeepEqual(result2, expected2) {
			fmt.Printf("❌ Test 2 failed: got %v, expected %v\n", result2, expected2)
		} else {
			fmt.Println("✓ Test 2 passed")
		}

		// Test case 3
		board3 := stringToByteBoard([][]string{
			{"O", "O", "O"},
			{"O", "O", "O"},
			{"O", "O", "O"},
		})

		expected3 := [][]string{
			{"O", "O", "O"},
			{"O", "O", "O"},
			{"O", "O", "O"},
		}

		solveFunc(board3)
		result3 := byteToStringBoard(board3)
		if !reflect.DeepEqual(result3, expected3) {
			fmt.Printf("❌ Test 3 failed: got %v, expected %v\n", result3, expected3)
		} else {
			fmt.Println("✓ Test 3 passed")
		}

		fmt.Println()
	}

	testSolve(solve, "DFS solution")
	testSolve(solveIterative, "BFS solution")
}
