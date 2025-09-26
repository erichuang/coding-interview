# Search in Rotated Sorted Array

## Problem Statement

There is an integer array `nums` sorted in ascending order (with distinct values).

Prior to being passed to your function, `nums` is possibly rotated at an unknown pivot index `k` (1 <= k < nums.length) such that the resulting array is `[nums[k], nums[k+1], ..., nums[n-1], nums[0], nums[1], ..., nums[k-1]]` (0-indexed). For example, `[0,1,2,4,5,6,7]` might be rotated at pivot index 3 and become `[4,5,6,7,0,1,2]`.

Given the array `nums` after the possible rotation and an integer `target`, return the index of `target` if it is in `nums`, or `-1` if it is not in `nums`.

You must write an algorithm with `O(log n)` runtime complexity.

## Constraints

- 1 <= nums.length <= 5000
- -10^4 <= nums[i] <= 10^4
- All values of nums are unique
- nums is an ascending array that is possibly rotated
- -10^4 <= target <= 10^4

## Examples

### Example 1

**Input:** nums = [4,5,6,7,0,1,2], target = 0
**Output:** 3

### Example 2

**Input:** nums = [4,5,6,7,0,1,2], target = 3
**Output:** -1

### Example 3

**Input:** nums = [1], target = 0
**Output:** -1

## Solution Approach

Use a modified binary search to handle the rotated sorted array. At each iteration:

1. Find the middle element
2. Determine which half is properly sorted (left or right)
3. Check if the target lies within the sorted half's range
4. Search in the appropriate half based on the target's position

The key insight is that in a rotated sorted array, at least one half will always be properly sorted, allowing us to determine where to search next.

**Time Complexity:** O(log n) - Binary search with constant time operations
**Space Complexity:** O(1) - Only using constant extra space
