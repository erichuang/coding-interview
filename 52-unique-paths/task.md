# Unique Paths

## Problem Statement

There is a robot on an m x n grid. The robot is initially located at the top-left corner (i.e., `grid[0][0]`). The robot tries to move to the bottom-right corner (i.e., `grid[m - 1][n - 1]`). The robot can only move either down or right at any point in time.

Given the two integers m and n, return the number of possible unique paths that the robot can take to reach the bottom-right corner.

The test cases are generated so that the answer will be less than or equal to 2 × 10^9.

## Constraints

- 1 ≤ m, n ≤ 100

## Examples

### Example 1

**Input:** m = 3, n = 7
**Output:** 28

### Example 2

**Input:** m = 3, n = 2
**Output:** 3
**Explanation:** From the top-left corner, there are a total of 3 ways to reach the bottom-right corner:

1. Right -> Down -> Down
2. Down -> Right -> Down
3. Down -> Down -> Right

### Example 3

**Input:** m = 1, n = 1
**Output:** 1

## Solution Approach

This is a classic dynamic programming problem that can be solved in multiple ways:

### Approach 1: Dynamic Programming

Create a 2D DP table where `dp[i][j]` represents the number of unique paths to reach cell `(i, j)`.

- Base case: `dp[0][j] = 1` and `dp[i][0] = 1` (only one way to reach any cell in first row/column)
- Recurrence: `dp[i][j] = dp[i-1][j] + dp[i][j-1]`

### Approach 2: Space-Optimized DP

Since we only need the previous row to calculate current row, we can use 1D array.

### Approach 3: Mathematical Solution

The problem is equivalent to finding the number of ways to choose (m-1) downs from (m+n-2) total moves.
This is C(m+n-2, m-1) = (m+n-2)! / ((m-1)! × (n-1)!)

**Time Complexity:**

- DP approach: O(m × n)
- Mathematical approach: O(min(m, n))

**Space Complexity:**

- 2D DP: O(m × n)
- 1D DP: O(n)
- Mathematical: O(1)
