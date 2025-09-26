# Combination Sum

## Problem Statement

Given an array of distinct integers `candidates` and a target integer `target`, return a list of all unique combinations of `candidates` where the chosen numbers sum to `target`. You may return the combinations in any order.

The same number may be chosen from `candidates` an unlimited number of times. Two combinations are unique if the frequency of at least one of the chosen numbers is different.

The test cases are generated such that the number of unique combinations that sum up to `target` is less than 150 combinations for the given input.

## Constraints

- 1 ≤ candidates.length ≤ 30
- 2 ≤ candidates[i] ≤ 40
- All elements of candidates are distinct.
- 1 ≤ target ≤ 40

## Examples

### Example 1

**Input:** candidates = [2,3,6,7], target = 7
**Output:** [[2,2,3],[7]]
**Explanation:**

```text
2 and 3 are candidates, and 2 + 2 + 3 = 7. Note that 2 can be used multiple times.
7 is a candidate, and 7 = 7.
These are the only two combinations.
```

### Example 2

**Input:** candidates = [2,3,5], target = 8
**Output:** [[2,2,2,2],[2,3,3],[3,5]]

### Example 3

**Input:** candidates = [2], target = 1
**Output:** []

## Solution Approach

Use backtracking to explore all possible combinations:

1. Sort candidates array for optimization
2. Use recursive backtracking:
   - Try each candidate starting from current index
   - Add candidate to current combination
   - Recursively search with reduced target
   - Remove candidate (backtrack) and try next
3. Avoid duplicates by starting from current index (not 0)

**Time Complexity:** O(N^(T/M)) where N is candidates length, T is target, M is minimal candidate value
**Space Complexity:** O(T/M) for recursion depth
