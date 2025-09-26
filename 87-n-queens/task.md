# N-Queens

## Problem Statement

The n-queens puzzle is the problem of placing n queens on an n×n chessboard such that no two queens attack each other.

Given an integer n, return all distinct solutions to the n-queens puzzle. You may return the answer in any order.

Each solution contains a distinct board configuration of the n-queens' placement, where 'Q' and '.' both indicate a queen and an empty space, respectively.

## Constraints

- 1 ≤ n ≤ 9

## Examples

### Example 1

**Input:** n = 4
**Output:** [[".Q..","...Q","Q...","..Q."],["..Q.","Q...","...Q",".Q.."]]
**Explanation:** There exist two distinct solutions to the 4-queens puzzle as shown above

### Example 2

**Input:** n = 1
**Output:** [["Q"]]

## Solution Approach

Use backtracking to place queens row by row:

1. Place queens one row at a time
2. For each row, try placing queen in each column
3. Check if placement is valid (no conflicts with previous queens)
4. Use sets to track occupied columns, diagonals, and anti-diagonals
5. Backtrack if no valid placement found

**Time Complexity:** O(n!) - Factorial time due to decreasing choices
**Space Complexity:** O(n²) - Board storage and recursion depth
