# Sliding Window Maximum

## Problem Statement

You are given an array of integers `nums`, there is a sliding window of size `k` which is moving from the very left of the array to the very right. You can only see the `k` numbers in the window. Each time the sliding window moves right by one position.

Return the max sliding window.

## Constraints

- 1 ≤ nums.length ≤ 10^5
- -10^4 ≤ nums[i] ≤ 10^4
- 1 ≤ k ≤ nums.length

## Examples

### Example 1

**Input:** nums = [1,3,-1,-3,5,3,6,7], k = 3
**Output:** [3,3,5,5,6,7]
**Explanation:**

```text
Window position                Max
---------------               -----
[1  3  -1] -3  5  3  6  7       3
 1 [3  -1  -3] 5  3  6  7       3
 1  3 [-1  -3  5] 3  6  7       5
 1  3  -1 [-3  5  3] 6  7       5
 1  3  -1  -3 [5  3  6] 7       6
 1  3  -1  -3  5 [3  6  7]      7
```

### Example 2

**Input:** nums = [1], k = 1
**Output:** [1]

## Solution Approach

Use a deque (double-ended queue) to maintain window elements in decreasing order:

1. Maintain indices in the deque, not values
2. For each element:
   - Remove indices outside current window from front
   - Remove indices of smaller elements from back (they'll never be maximum)
   - Add current index to back
   - The front of deque always contains the maximum element's index

**Time Complexity:** O(n) - Each element is added and removed at most once
**Space Complexity:** O(k) - Deque stores at most k elements
