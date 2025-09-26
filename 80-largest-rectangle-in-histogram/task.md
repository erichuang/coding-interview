# Largest Rectangle in Histogram

## Problem Statement

Given an array of integers `heights` representing the histogram's bar height where the width of each bar is 1, return the area of the largest rectangle in the histogram.

## Examples

### Example 1

```text
Input: heights = [2,1,5,6,2,3]
Output: 10
Explanation: The largest rectangle is shown in the red border, which has an area = width * height = 5 * 2 = 10.
```

### Example 2

```text
Input: heights = [2,4]
Output: 4
```

### Example 3

```text
Input: heights = [1,1]
Output: 2
```

## Constraints

- `1 <= heights.length <= 10^5`
- `0 <= heights[i] <= 10^4`

## Solution Approaches

### Approach 1: Stack-Based Solution (Optimal)

Use a stack to keep track of increasing heights and calculate area when a smaller height is encountered.

**Time Complexity:** O(n)
**Space Complexity:** O(n)

### Approach 2: Brute Force

For each bar, expand left and right to find maximum width with current height as minimum.

**Time Complexity:** O(n²)
**Space Complexity:** O(1)

### Approach 3: Divide and Conquer

Recursively find the minimum height and calculate areas on left and right subarrays.

**Time Complexity:** O(n log n) average, O(n²) worst case
**Space Complexity:** O(log n)

## Key Insights

1. Stack maintains indices of bars in increasing order of heights
2. When current height is smaller than stack top, calculate area using stack top as height
3. Width is determined by current index and the index after popping from stack
4. Handle remaining stack elements after processing all bars

## Tags

- Array
- Stack
- Monotonic Stack
