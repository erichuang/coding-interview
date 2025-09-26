# Word Search

## Problem Statement

Given an `m x n` grid of characters `board` and a string `word`, return `true` if `word` exists in the grid.

The word can be constructed from letters of sequentially adjacent cells, where adjacent cells are horizontally or vertically neighboring. The same letter cell may not be used more than once.

## Constraints

- m == board.length
- n = board[i].length
- 1 ≤ m, n ≤ 6
- 1 ≤ word.length ≤ 15
- board and word consists of only lowercase and uppercase English letters.

## Examples

### Example 1

**Input:** board = [["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], word = "ABCCED"
**Output:** true

### Example 2

**Input:** board = [["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], word = "SEE"
**Output:** true

### Example 3

**Input:** board = [["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], word = "ABCB"
**Output:** false

## Solution Approach

Use backtracking with DFS to explore all possible paths:

1. For each cell in the board, try starting the word search from that cell
2. Use DFS with backtracking:
   - Check if current character matches word[index]
   - Mark cell as visited (temporarily modify it)
   - Recursively search in 4 directions for next character
   - Backtrack by restoring original character
3. Return true if word is found, false otherwise

**Time Complexity:** O(m × n × 4^L) where L is word length
**Space Complexity:** O(L) for recursion depth
