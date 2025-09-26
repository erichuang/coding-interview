# First Missing Positive

## Problem Statement

Given an unsorted integer array `nums`, return the smallest missing positive integer.

You must implement an algorithm that runs in `O(n)` time and uses constant extra space.

## Constraints

- 1 ≤ nums.length ≤ 5 * 10^5
- -2^31 ≤ nums[i] ≤ 2^31 - 1

## Examples

### Example 1

**Input:** nums = [1,2,0]
**Output:** 3

### Example 2

**Input:** nums = [3,4,-1,1]
**Output:** 2

### Example 3

**Input:** nums = [7,8,9,11,12]
**Output:** 1

## Solution Approach

Use the array itself as a hash table. Place each positive integer `x` at index `x-1` if possible. Then find the first index where `nums[i] != i+1`.

**Time Complexity:** O(n) - Each element is moved at most once
**Space Complexity:** O(1) - Only constant extra space used