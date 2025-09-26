# Contains Duplicate

## Problem Statement

Given an integer array `nums`, return `true` if any value appears **at least twice** in the array, and return `false` if every element is distinct.

## Constraints

- 1 <= nums.length <= 10^5
- -10^9 <= nums[i] <= 10^9

## Examples

### Example 1

**Input:** nums = [1,2,3,1]
**Output:** true

### Example 2

**Input:** nums = [1,2,3,4]
**Output:** false

### Example 3

**Input:** nums = [1,1,1,3,3,4,3,2,4,2]
**Output:** true

## Solution Approach

There are several approaches to solve this problem:

### Approach 1: Hash Set

Use a hash set to track seen numbers. If we encounter a number already in the set, we found a duplicate.

**Algorithm:**

1. Create an empty set
2. Iterate through array
3. If current number is in set, return true
4. Add current number to set
5. If we finish the loop, return false

### Approach 2: Sorting

Sort the array and check adjacent elements for duplicates.

### Approach 3: Hash Map with Count

Count frequency of each element and check if any has count > 1.

**Time Complexity:**

- Hash Set: O(n) - Single pass through array
- Sorting: O(n log n) - Due to sorting
- Hash Map: O(n) - Single pass through array

**Space Complexity:**

- Hash Set: O(n) - In worst case, store all unique elements
- Sorting: O(1) - If in-place sorting
- Hash Map: O(n) - Store count for all unique elements
