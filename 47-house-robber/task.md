# House Robber

## Problem Statement

You are a professional robber planning to rob houses along a street. Each house has a certain amount of money stashed, the only constraint stopping you from robbing each of them is that adjacent houses have security systems connected and **it will automatically contact the police if two adjacent houses were broken into on the same night**.

Given an integer array `nums` representing the amount of money of each house, return the maximum amount of money you can rob tonight **without alerting the police**.

## Constraints

- 1 ≤ nums.length ≤ 100
- 0 ≤ nums[i] ≤ 400

## Examples

### Example 1

**Input:** nums = [1,2,3,1]

**Output:** 4

**Explanation:** Rob house 1 (money = 1) and then rob house 3 (money = 3). Total amount you can rob = 1 + 3 = 4.

### Example 2

**Input:** nums = [2,7,9,3,1]

**Output:** 12

**Explanation:** Rob house 1 (money = 2), rob house 3 (money = 9) and rob house 5 (money = 1). Total amount you can rob = 2 + 9 + 1 = 12.

### Example 3

**Input:** nums = [2,1,1,2]

**Output:** 4

**Explanation:** Rob house 1 (money = 2) and house 4 (money = 2). Total = 4.

### Example 4

**Input:** nums = [5]

**Output:** 5

**Explanation:** Only one house to rob.

## Solution Approach

This is a classic dynamic programming problem. For each house, we have two choices:
1. **Rob this house:** Take current house value + max money from houses before the previous house
2. **Don't rob this house:** Take max money up to the previous house

**Recurrence relation:** `dp[i] = max(dp[i-1], nums[i] + dp[i-2])`

**Base cases:**
- `dp[0] = nums[0]` (rob first house)
- `dp[1] = max(nums[0], nums[1])` (rob better of first two houses)

**Three approaches:**

### Approach 1: DP Array
Store results for all houses using O(n) space.

### Approach 2: Space-Optimized DP
Only track previous two values using O(1) space.

### Approach 3: Recursive with Memoization
Top-down approach with caching.

**Time Complexity:** O(n) for all approaches
**Space Complexity:** O(1) for optimized approach, O(n) for others
