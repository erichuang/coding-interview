# Longest Increasing Subsequence

## Problem Description

Given an integer array `nums`, return the length of the longest strictly increasing subsequence.

A **subsequence** is a sequence that can be derived from an array by deleting some or no elements without changing the order of the remaining elements. For example, `[3,6,2,7]` is a subsequence of the array `[0,3,1,6,2,2,7]`.

## Constraints

- `1 <= nums.length <= 2500`
- `-10^4 <= nums[i] <= 10^4`

## Examples

### Example 1
```
Input: nums = [10,9,2,5,3,7,101,18]
Output: 4
Explanation: The longest increasing subsequence is [2,3,7,18], therefore the length is 4.
```

### Example 2
```
Input: nums = [0,1,0,3,2,3]
Output: 4
Explanation: The longest increasing subsequence is [0,1,2,3], therefore the length is 4.
```

### Example 3
```
Input: nums = [7,7,7,7,7,7,7]
Output: 1
Explanation: The longest increasing subsequence is [7], therefore the length is 1.
```

## Solution Approaches

### Approach 1: Dynamic Programming O(n²)
Use DP where `dp[i]` represents the length of the longest increasing subsequence ending at index `i`.

**Algorithm:**
1. Initialize `dp` array where `dp[i] = 1` (each element forms subsequence of length 1)
2. For each position `i`, check all previous positions `j < i`
3. If `nums[j] < nums[i]`, update `dp[i] = max(dp[i], dp[j] + 1)`
4. Return maximum value in `dp` array

**Time Complexity:** O(n²)
**Space Complexity:** O(n)

### Approach 2: Binary Search + Patience Sorting O(n log n)
Use binary search to maintain a `tails` array where `tails[i]` is the smallest ending element of all increasing subsequences of length `i+1`.

**Algorithm:**
1. Initialize empty `tails` array
2. For each number in input:
   - If number is larger than all elements in `tails`, append it
   - Otherwise, binary search for the position to replace the smallest element ≥ current number
3. Length of `tails` array is the LIS length

**Time Complexity:** O(n log n)
**Space Complexity:** O(n)

### Approach 3: Segment Tree / Fenwick Tree (Coordinate Compression)
For handling larger value ranges efficiently using coordinate compression and range maximum queries.

**Algorithm:**
1. Coordinate compress the input values
2. Use segment tree to maintain maximum LIS length for each value range
3. For each number, query maximum LIS length for smaller values
4. Update the segment tree with new LIS length for current value

**Time Complexity:** O(n log n)
**Space Complexity:** O(n)

### Key Insights
- The patience sorting approach is optimal for the basic LIS problem
- The `tails` array in patience sorting doesn't represent actual LIS, but its length equals LIS length
- Binary search works because `tails` array is always sorted
- DP approach allows easy reconstruction of actual subsequence
- For very large value ranges, coordinate compression with segment trees can be useful
