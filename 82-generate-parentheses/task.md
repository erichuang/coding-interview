# Generate Parentheses

## Problem Statement

Given `n` pairs of parentheses, write a function to generate all combinations of well-formed parentheses.

## Examples

### Example 1

```text
Input: n = 3
Output: ["((()))","(()())","(())()","()(())","()()()"]
```

### Example 2

```text
Input: n = 1
Output: ["()"]
```

### Example 3

```text
Input: n = 2
Output: ["(())","()()"]
```

## Constraints

- `1 <= n <= 8`

## Solution Approaches

### Approach 1: Backtracking (Optimal)

Use backtracking to build valid parentheses combinations by tracking open and close counts.

**Time Complexity:** O(4^n / √n) - Catalan number
**Space Complexity:** O(n) - recursion depth

### Approach 2: Dynamic Programming

Build combinations by adding parentheses to smaller valid combinations.

**Time Complexity:** O(4^n / √n)
**Space Complexity:** O(4^n / √n)

### Approach 3: Iterative with Stack

Use a stack to simulate the backtracking process iteratively.

**Time Complexity:** O(4^n / √n)
**Space Complexity:** O(4^n / √n)

## Key Insights

1. At any point, number of open parentheses must not exceed `n`
2. Number of close parentheses must not exceed number of open parentheses used
3. Valid combination has exactly `n` open and `n` close parentheses
4. The number of valid combinations is the `n-th` Catalan number

## Tags

- String
- Dynamic Programming
- Backtracking
