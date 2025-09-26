# 72. Find All Numbers Disappeared in an Array

## Problem Statement

Given an array `nums` of `n` integers where `nums[i]` is in the range `[1, n]`, return an array of all the integers in the range `[1, n]` that do not appear in `nums`.

## Examples

### Example 1

```text
Input: nums = [4,3,2,7,8,2,3,1]
Output: [5,6]
```

### Example 2

```text
Input: nums = [1,1]
Output: [2]
```

## Constraints

- `n == nums.length`
- `1 <= n <= 10^5`
- `1 <= nums[i] <= n`

## Follow up

Could you do it without extra space and in O(n) runtime? You may assume the returned list does not count as extra space.

## Solution Approaches

### Approach 1: Hash Set

Use a set to track present numbers and find missing ones.

**Time Complexity:** O(n)
**Space Complexity:** O(n)

### Approach 2: Mark Present Numbers (Optimal)

Use the array itself as a hash map by marking indices:

- For each number x, mark nums[x-1] as negative (if positive)
- Numbers with positive values at the end indicate missing numbers

**Time Complexity:** O(n)
**Space Complexity:** O(1)

### Approach 3: Cyclic Sort Approach

Place each number at its correct position and find missing ones.

**Time Complexity:** O(n)
**Space Complexity:** O(1)

### Approach 4: Boolean Array

Use an additional boolean array to mark present numbers.

**Time Complexity:** O(n)
**Space Complexity:** O(n)
