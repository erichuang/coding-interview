# Container With Most Water

## Problem Statement

You are given an integer array `height` of length `n`. There are `n` vertical lines drawn such that the two endpoints of the `i`th line are `(i, 0)` and `(i, height[i])`.

Find two lines that together with the x-axis form a container that can hold the most water.

Return the maximum amount of water a container can store.

Notice that you may not slant the container.

## Constraints

- n == height.length
- 2 ≤ n ≤ 10^5
- 0 ≤ height[i] ≤ 10^4

## Examples

### Example 1

**Input:** height = [1,8,6,2,5,4,8,3,7]
**Output:** 49
**Explanation:** The above vertical lines are represented by array [1,8,6,2,5,4,8,3,7]. The max area of water the container can contain is 49.

### Example 2

**Input:** height = [1,1]
**Output:** 1

## Solution Approach

Use two-pointer technique. Start with pointers at both ends and move the pointer with smaller height inward. This ensures we don't miss the optimal solution while reducing the search space.

**Time Complexity:** O(n) - Single pass with two pointers
**Space Complexity:** O(1) - Only constant extra space used