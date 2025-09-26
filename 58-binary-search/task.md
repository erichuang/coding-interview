# Binary Search

## Problem Statement

Given an array of integers `nums` which is sorted in ascending order, and an integer `target`, write a function to search `target` in `nums`. If `target` exists, then return its index. Otherwise, return `-1`.

You must write an algorithm with `O(log n)` runtime complexity.

## Constraints

- 1 ≤ nums.length ≤ 10^4
- -10^4 ≤ nums[i], target ≤ 10^4
- All the integers in nums are unique.
- nums is sorted in ascending order.

## Examples

### Example 1

**Input:** nums = [-1,0,3,5,9,12], target = 9
**Output:** 4
**Explanation:** 9 exists in nums and its index is 4

### Example 2

**Input:** nums = [-1,0,3,5,9,12], target = 2
**Output:** -1
**Explanation:** 2 does not exist in nums so return -1

## Solution Approach

Classic binary search algorithm that repeatedly divides the search space in half.

**Algorithm:**

- Initialize `left = 0`, `right = len(nums) - 1`
- While `left <= right`:
  - Calculate `mid = left + (right - left) // 2`
  - If `nums[mid] == target`, return `mid`
  - If `nums[mid] < target`, search right half: `left = mid + 1`
  - If `nums[mid] > target`, search left half: `right = mid - 1`
- Return -1 if not found

**Time Complexity:** O(log n)
**Space Complexity:** O(1)
