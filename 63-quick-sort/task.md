# Quick Sort

## Problem Statement

Implement the quicksort algorithm to sort an array of integers in ascending order.

Quicksort is a divide-and-conquer algorithm that works by:

1. Choosing a 'pivot' element from the array
2. Partitioning other elements into two sub-arrays according to whether they are less than or greater than the pivot
3. Recursively sorting the sub-arrays

## Constraints

- 1 <= nums.length <= 50000
- -50000 <= nums[i] <= 50000

## Examples

### Example 1

**Input:** nums = [3, 6, 8, 10, 1, 2, 1]
**Output:** [1, 1, 2, 3, 6, 8, 10]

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

Quicksort is an efficient, comparison-based sorting algorithm that uses the divide-and-conquer approach:

**Choose Pivot:** Select a pivot element (commonly the last element, first element, or random element).

**Partition:** Rearrange the array so that elements smaller than the pivot come before it, and elements greater come after it.

**Recursively Sort:** Apply quicksort to the sub-arrays on either side of the pivot.

The partition operation is key:

1. Place pivot at the end
2. Keep track of the position for the next smaller element
3. Traverse array and swap elements smaller than pivot to the left
4. Place pivot in its correct position

**Time Complexity:**

- Average case: O(n log n) - Good pivot choices lead to balanced partitions
- Worst case: O(n²) - Poor pivot choices (e.g., already sorted array with first/last pivot)

**Space Complexity:** O(log n) - Due to recursive call stack in average case (O(n) in worst case)
