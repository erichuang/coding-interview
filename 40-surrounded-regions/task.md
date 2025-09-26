# Surrounded Regions

## Problem Statement

Given an `m x n` matrix `board` containing `'X'` and `'O'`, capture all regions that are 4-directionally surrounded by `'X'`.

A region is captured by flipping all `'O'`s into `'X'`s in that surrounded region.

## Constraints

- m == board.length
- n == board[i].length
- 1 ≤ m, n ≤ 200
- board[i][j] is 'X' or 'O'.

## Examples

### Example 1

**Input:**
```
board = [["X","X","X","X"],
         ["X","O","O","X"],
         ["X","X","O","X"],
         ["X","O","X","X"]]
```

**Output:**
```
[["X","X","X","X"],
 ["X","X","X","X"],
 ["X","X","X","X"],
 ["X","O","X","X"]]
```

**Explanation:** Notice that an 'O' should not be flipped if:
- It is on the border, or
- It is adjacent to an 'O' that should not be flipped.
The bottom 'O' is on the border, so it is not flipped.

### Example 2

**Input:** board = [["X"]]
**Output:** [["X"]]

### Example 3

**Input:**
```
board = [["O","O","O"],
         ["O","O","O"],
         ["O","O","O"]]
```

**Output:**
```
[["O","O","O"],
 ["O","O","O"],
 ["O","O","O"]]
```

**Explanation:** All 'O's are on the border or connected to border 'O's, so none are captured.

## Solution Approach

The key insight is that any 'O' that is connected to the border cannot be captured. We need to:

1. **Identify safe 'O's:** Start from all border 'O's and mark all connected 'O's as safe using DFS/BFS
2. **Capture remaining 'O's:** Any 'O' not marked as safe can be flipped to 'X'

**Algorithm:**

1. Traverse all border cells
2. For each border 'O', run DFS to mark all connected 'O's as safe (temporarily mark as '*')
3. Traverse the entire board:
   - Convert remaining 'O's to 'X' (these are surrounded)
   - Convert '*' back to 'O' (these are safe)

**Time Complexity:** O(m × n) where m, n are board dimensions
**Space Complexity:** O(m × n) for recursion stack in worst case
