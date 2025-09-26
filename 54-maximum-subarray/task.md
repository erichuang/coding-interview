# Maximum Subarray

## Problem Statement

Given an integer array `nums`, find the subarray with the largest sum, and return its sum.

A subarray is a contiguous non-empty sequence of elements within an array.

## Constraints

- 1 ≤ nums.length ≤ 10^5
- -10^4 ≤ nums[i] ≤ 10^4

## Examples

### Example 1

**Input:** nums = [-2,1,-3,4,-1,2,1,-5,4]
**Output:** 6
**Explanation:** The subarray [4,-1,2,1] has the largest sum 6.

### Example 2

**Input:** nums = [1]
**Output:** 1
**Explanation:** The subarray [1] has the largest sum 1.

### Example 3

**Input:** nums = [5,4,-1,7,8]
**Output:** 23
**Explanation:** The subarray [5,4,-1,7,8] has the largest sum 23.

## Solution Approach

This is the classic "Maximum Subarray Problem" that can be solved optimally using Kadane's Algorithm.

### Kadane's Algorithm

The key insight is that at each position, we decide whether to:

1. Start a new subarray from current element, or
2. Extend the existing subarray by including current element

We choose the option that gives us the larger sum.

**Algorithm:**

- Maintain `current_sum` (maximum sum ending at current position)
- Maintain `max_sum` (global maximum found so far)
- For each element: `current_sum = max(nums[i], current_sum + nums[i])`
- Update `max_sum = max(max_sum, current_sum)`

### Alternative Approaches

1. **Brute Force:** Check all possible subarrays - O(n²) or O(n³)
2. **Divide and Conquer:** Split array and find max in left, right, and crossing subarrays - O(n log n)
3. **Dynamic Programming:** Similar to Kadane's but with explicit DP array - O(n)

**Time Complexity:** O(n) - Single pass through array
**Space Complexity:** O(1) - Only constant extra space needed
