# Kth Largest Element in an Array

## Problem Statement

Given an integer array `nums` and an integer `k`, return the `k`th largest element in the array.

Note that it is the `k`th largest element in the sorted order, not the `k`th distinct element.

Can you solve it without sorting?

## Constraints

- 1 <= k <= nums.length <= 10^5
- -10^4 <= nums[i] <= 10^4

## Examples

### Example 1

**Input:** nums = [3,2,1,5,6,4], k = 2
**Output:** 5

### Example 2

**Input:** nums = [3,2,3,1,2,4,5,5,6], k = 4
**Output:** 4

## Solution Approach

There are several approaches to solve this problem:

### Approach 1: Quickselect (Optimal)

Use a modified version of quicksort's partition algorithm. Instead of recursing on both sides, only recurse on the side containing the kth largest element.

**Algorithm:**

1. Use partition to find the pivot's final position
2. If pivot is at position `len(nums) - k`, we found the answer
3. If pivot position > `len(nums) - k`, search left side
4. If pivot position < `len(nums) - k`, search right side

### Approach 2: Min Heap

Maintain a min heap of size k. The root will be the kth largest element.

### Approach 3: Sorting

Sort the array and return `nums[len(nums) - k]`.

**Time Complexity:**

- Quickselect: O(n) average case, O(n²) worst case
- Min Heap: O(n log k)
- Sorting: O(n log n)

**Space Complexity:**

- Quickselect: O(1)
- Min Heap: O(k)
- Sorting: O(1) or O(n) depending on sorting algorithm
