# Three Sum

## Problem Statement

Given an integer array `nums`, return all the triplets `[nums[i], nums[j], nums[k]]` such that `i != j`, `i != k`, and `j != k`, and `nums[i] + nums[j] + nums[k] == 0`.

Notice that the solution set must not contain duplicate triplets.

## Constraints

- 3 ≤ nums.length ≤ 3000
- -10^5 ≤ nums[i] ≤ 10^5

## Examples

### Example 1

**Input:** nums = [-1,0,1,2,-1,-4]
**Output:** [[-1,-1,2],[-1,0,1]]
**Explanation:**
nums[0] + nums[1] + nums[2] = (-1) + 0 + 1 = 0.
nums[1] + nums[2] + nums[4] = 0 + 1 + (-1) = 0.
The distinct triplets are [-1,0,1] and [-1,-1,2].

### Example 2

**Input:** nums = [0,1,1]
**Output:** []
**Explanation:** The only possible triplet does not sum up to 0.

### Example 3

**Input:** nums = [0,0,0]
**Output:** [[0,0,0]]
**Explanation:** The only possible triplet sums up to 0.

## Solution Approach

1. Sort the array to enable two-pointer technique and easy duplicate handling
2. For each element at index i, use two pointers (left and right) to find pairs that sum to -nums[i]
3. Skip duplicates to avoid duplicate triplets in the result
4. Use two-pointer technique to efficiently find valid pairs

**Time Complexity:** O(n²) - Nested loops with two-pointer search
**Space Complexity:** O(1) - Excluding output array, only constant extra space used