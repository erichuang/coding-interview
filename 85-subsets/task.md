# Subsets

## Problem Statement

Given an integer array `nums` of unique elements, return all possible subsets (the power set).

The solution set must not contain duplicate subsets. Return the solution in any order.

## Constraints

- 1 ≤ nums.length ≤ 10
- -10 ≤ nums[i] ≤ 10
- All the numbers of nums are unique.

## Examples

### Example 1

**Input:** nums = [1,2,3]
**Output:** [[],[1],[2],[1,2],[3],[1,3],[2,3],[1,2,3]]

### Example 2

**Input:** nums = [0]
**Output:** [[],[0]]

## Solution Approach

Use backtracking to generate all subsets:

1. For each element, we have two choices: include it or exclude it
2. Start with empty subset
3. At each step, try including current element and excluding it
4. Use index to avoid duplicates and maintain order

Alternative approaches:

- Bit manipulation: Each subset corresponds to a binary number
- Iterative: Build subsets by adding each element to existing subsets

**Time Complexity:** O(2^n × n) - Generate 2^n subsets, each taking O(n) to construct
**Space Complexity:** O(2^n × n) - Store 2^n subsets, each of average size n/2
