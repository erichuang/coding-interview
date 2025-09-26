# Jump Game II

## Problem Statement

You are given a 0-indexed array of integers `nums` of length `n`. You are initially positioned at `nums[0]`.

Each element `nums[i]` represents the maximum length of a forward jump from index `i`. In other words, if you are at `nums[i]`, you can jump to any `nums[i + j]` where:

- 0 ≤ j ≤ nums[i] and
- i + j < n

Return the minimum number of jumps to reach `nums[n - 1]`.

The test cases are generated such that you can reach `nums[n - 1]`.

## Constraints

- 1 ≤ nums.length ≤ 10^4
- 0 ≤ nums[i] ≤ 1000
- It's guaranteed that you can reach nums[n - 1].

## Examples

### Example 1

**Input:** nums = [2,3,1,1,4]
**Output:** 2
**Explanation:** The minimum number of jumps to reach the last index is 2. Jump 1 step from index 0 to 1, then 3 steps to the last index.

### Example 2

**Input:** nums = [2,3,0,1,4]
**Output:** 2

## Solution Approach

Use greedy approach with BFS-like traversal:

1. Think of this as finding shortest path in implicit graph
2. Use BFS approach: process positions level by level
3. For each level (jump count), find the furthest reachable position
4. Keep track of current range and next range boundaries
5. Increment jumps when we need to extend beyond current range

**Time Complexity:** O(n) - Each position visited at most once
**Space Complexity:** O(1) - Only using constant extra space
