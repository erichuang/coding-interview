# Search a 2D Matrix

## Problem Statement

You are given an `m x n` integer matrix `matrix` with the following two properties:

- Each row is sorted in non-decreasing order.
- The first integer of each row is greater than the last integer of the previous row.

Given an integer `target`, return `true` if `target` is in `matrix` or `false` otherwise.

You must write a solution in `O(log(m * n))` time complexity.

## Constraints

- m == matrix.length
- n == matrix[i].length
- 1 <= m, n <= 100
- -10^4 <= matrix\[i]\[j], target <= 10^4

## Examples

### Example 1

**Input:** matrix = [[1,3,5,7],[10,11,16,20],[23,30,34,60]], target = 3
**Output:** true

### Example 2

**Input:** matrix = [[1,3,5,7],[10,11,16,20],[23,30,34,60]], target = 13
**Output:** false

## Solution Approach

Since the matrix has the special properties (each row sorted, and first element of each row > last element of previous row), we can treat the entire matrix as a single sorted array and perform binary search.

The key insight is to map 2D indices to 1D indices:

- For a matrix with `m` rows and `n` columns
- 1D index `i` maps to 2D position `[i // n, i % n]`
- 2D position `[row, col]` maps to 1D index `row * n + col`

Algorithm:

1. Use binary search on the conceptual 1D array of size `m * n`
2. Convert 1D indices to 2D coordinates to access matrix elements
3. Compare with target and adjust search boundaries accordingly

**Time Complexity:** O(log(m*n)) - Binary search on m*n elements
**Space Complexity:** O(1) - Only using constant extra space
