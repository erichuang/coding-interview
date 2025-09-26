# Climbing Stairs

## Problem Statement

You are climbing a staircase. It takes `n` steps to reach the top.

Each time you can either climb 1 or 2 steps. In how many distinct ways can you climb to the top?

## Constraints

- 1 ≤ n ≤ 45

## Examples

### Example 1

**Input:** n = 2

**Output:** 2

**Explanation:** There are two ways to climb to the top:
1. 1 step + 1 step
2. 2 steps

### Example 2

**Input:** n = 3

**Output:** 3

**Explanation:** There are three ways to climb to the top:
1. 1 step + 1 step + 1 step
2. 1 step + 2 steps
3. 2 steps + 1 step

### Example 3

**Input:** n = 4

**Output:** 5

**Explanation:** There are five ways to climb to the top:
1. 1+1+1+1
2. 1+1+2
3. 1+2+1
4. 2+1+1
5. 2+2

## Solution Approach

This is a classic dynamic programming problem that follows the Fibonacci sequence pattern.

**Key insight:** To reach step `n`, you can come from:
- Step `n-1` (climb 1 step)
- Step `n-2` (climb 2 steps)

Therefore: `ways(n) = ways(n-1) + ways(n-2)`

**Base cases:**
- `ways(1) = 1` (only one way: climb 1 step)
- `ways(2) = 2` (two ways: 1+1 or 2)

**Three approaches:**

### Approach 1: Recursive (Exponential Time)
Simple but inefficient due to repeated subproblems.

### Approach 2: Memoization (Top-Down DP)
Cache results of subproblems to avoid recomputation.

### Approach 3: Iterative (Bottom-Up DP)
Build solution iteratively, optimal space usage with O(1) space.

**Time Complexity:** O(n) for optimal solutions
**Space Complexity:** O(1) for iterative approach, O(n) for memoization
