# Intersection of Two Arrays

## Problem Statement

Given two integer arrays `nums1` and `nums2`, return an array of their intersection. Each element in the result must be **unique** and you may return the result in **any order**.

## Constraints

- 1 <= nums1.length, nums2.length <= 1000
- 0 <= nums1[i], nums2[i] <= 1000

## Examples

### Example 1

**Input:** nums1 = [1,2,2,1], nums2 = [2,2]
**Output:** [2]

### Example 2

**Input:** nums1 = [4,9,5], nums2 = [9,4,9,8,4]
**Output:** [9,4]
**Explanation:** [4,9] is also accepted.

## Solution Approach

There are several approaches to solve this problem:

### Approach 1: Hash Set

Convert both arrays to sets and find their intersection.

**Algorithm:**

1. Convert nums1 to a set
2. Convert nums2 to a set
3. Return intersection of both sets

### Approach 2: Two Hash Sets

Use one set to store elements from first array, then check second array against this set.

**Algorithm:**

1. Add all elements from nums1 to a set
2. For each element in nums2, if it exists in set, add to result
3. Return unique results

### Approach 3: Sorting + Two Pointers

Sort both arrays and use two pointers to find common elements.

### Approach 4: Binary Search

For each element in smaller array, perform binary search in larger array.

**Time Complexity:**

- Hash Set: O(n + m) where n and m are lengths of arrays
- Two Hash Sets: O(n + m)
- Sorting + Two Pointers: O(n log n + m log m)
- Binary Search: O(min(n,m) * log(max(n,m)))

**Space Complexity:**

- Hash Set: O(n + m) for storing sets
- Two Hash Sets: O(n) for storing first array
- Sorting + Two Pointers: O(1) if in-place sorting
- Binary Search: O(1)
