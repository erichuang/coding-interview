# Merge Sort

## Problem Statement

Implement the merge sort algorithm to sort an array of integers in ascending order.

Merge sort is a divide-and-conquer algorithm that works by:

1. Dividing the unsorted list into n sublists, each containing one element (a list of one element is considered sorted)
2. Repeatedly merging sublists to produce new sorted sublists until there is only one sublist remaining

## Constraints

- 1 <= nums.length <= 50000
- -50000 <= nums[i] <= 50000

## Examples

### Example 1

**Input:** nums = [5, 2, 3, 1]
**Output:** [1, 2, 3, 5]

### Example 2

**Input:** nums = [5, 1, 1, 2, 0, 0]
**Output:** [0, 0, 1, 1, 2, 5]

### Example 3

**Input:** nums = [1]
**Output:** [1]

### Example 4

**Input:** nums = []
**Output:** []

## Solution Approach

Merge sort is a stable, comparison-based sorting algorithm that follows the divide-and-conquer paradigm:

**Divide:** Split the array into two halves recursively until each subarray has one element.

**Conquer:** Merge the sorted subarrays back together in sorted order.

The merge operation is the key:

1. Compare elements from the two sorted subarrays
2. Place the smaller element into the result array
3. Continue until all elements are merged

**Time Complexity:** O(n log n) - Always divides array in half (log n levels) and merges in linear time (n) at each level
**Space Complexity:** O(n) - Requires additional space for temporary arrays during merging
