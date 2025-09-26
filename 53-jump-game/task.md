# Jump Game

## Problem Description

You are given an integer array `nums`. You are initially positioned at the array's **first index**, and each element in the array represents your maximum jump length at that position.

Return `true` if you can reach the last index, or `false` otherwise.

## Constraints

- `1 <= nums.length <= 10^4`
- `0 <= nums[i] <= 10^5`

## Examples

### Example 1
```
Input: nums = [2,3,1,1,4]
Output: true
Explanation: Jump 1 step from index 0 to 1, then 3 steps to the last index.
```

### Example 2
```
Input: nums = [3,2,1,0,4]
Output: false
Explanation: You will always arrive at index 3. Its maximum jump length is 0, which makes it impossible to reach the last index.
```

## Solution Approaches

### Approach 1: Greedy (Optimal)
Track the furthest position reachable so far. If we can reach a position, we can reach all positions before it.

**Algorithm:**
1. Initialize `max_reach = 0`
2. Iterate through array up to `max_reach`
3. For each position `i`, update `max_reach = max(max_reach, i + nums[i])`
4. If `max_reach >= len(nums) - 1`, return `true`
5. If we cannot proceed further (`i > max_reach`), return `false`

**Time Complexity:** O(n)
**Space Complexity:** O(1)

### Approach 2: Dynamic Programming
Use DP where `dp[i]` represents whether we can reach position `i`.

**Algorithm:**
1. Initialize `dp` array with `dp[0] = true`
2. For each position `i` that is reachable:
   - Mark all positions `j` where `i + nums[i] >= j` as reachable
3. Return `dp[len(nums) - 1]`

**Time Complexity:** O(n²) in worst case
**Space Complexity:** O(n)

### Approach 3: BFS
Treat as graph problem where each position is a node and possible jumps are edges.

**Algorithm:**
1. Use BFS starting from position 0
2. For each position, explore all reachable positions within jump range
3. Return `true` if we reach the last index
4. Use visited set to avoid revisiting positions

**Time Complexity:** O(n²) in worst case
**Space Complexity:** O(n)

### Approach 4: Backtracking (Recursive)
Recursively try all possible jumps from each position.

**Algorithm:**
1. Define recursive function `canReach(position)`
2. Base case: if `position >= len(nums) - 1`, return `true`
3. Try all jumps from 1 to `nums[position]`
4. Use memoization to optimize

**Time Complexity:** O(n²) with memoization
**Space Complexity:** O(n)

### Key Insights
- Greedy approach is optimal: we only need to track the furthest reachable position
- If we encounter a position we cannot reach, we cannot proceed further
- The problem has optimal substructure but greedy works better than DP
- Zero values create "traps" that may block progress