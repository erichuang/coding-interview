# Permutations

## Problem Statement

Given an array `nums` of distinct integers, return all the possible permutations. You can return the answer in any order.

## Constraints

- 1 ≤ nums.length ≤ 6
- -10 ≤ nums[i] ≤ 10
- All the integers of nums are unique.

## Examples

### Example 1

**Input:** nums = [1,2,3]
**Output:** [[1,2,3],[1,3,2],[2,1,3],[2,3,1],[3,1,2],[3,2,1]]

### Example 2

**Input:** nums = [0,1]
**Output:** [[0,1],[1,0]]

### Example 3

**Input:** nums = [1]
**Output:** [[1]]

## Solution Approach

Use backtracking to generate all permutations:

1. Start with empty permutation
2. For each position, try all unused numbers
3. Add number to current permutation and mark as used
4. Recursively fill next position
5. Backtrack by removing number and marking as unused

**Time Complexity:** O(n × n!) - Generate n! permutations, each taking O(n) to construct
**Space Complexity:** O(n) - Recursion depth and used array
