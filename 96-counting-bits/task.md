# Counting Bits

## Problem Statement

Given an integer `n`, return an array `ans` of length `n + 1` such that for each `i` (0 ≤ i ≤ n), `ans[i]` is the number of `1`'s in the binary representation of `i`.

## Constraints

- 0 ≤ n ≤ 10^5

## Examples

### Example 1

**Input:** n = 2
**Output:** [0,1,1]
**Explanation:**

```text
0 --> 0
1 --> 1
2 --> 10
```

### Example 2

**Input:** n = 5
**Output:** [0,1,1,2,1,2]
**Explanation:**

```text
0 --> 0
1 --> 1
2 --> 10
3 --> 11
4 --> 100
5 --> 101
```

## Solution Approaches

### Approach 1: Dynamic Programming with i & (i-1)

Use the relationship: `dp[i] = dp[i & (i-1)] + 1`

### Approach 2: Dynamic Programming with i >> 1

Use the relationship: `dp[i] = dp[i >> 1] + (i & 1)`

### Approach 3: Dynamic Programming with Offset

Track powers of 2 and use offset pattern.

**Time Complexity:** O(n) - Single pass with constant work per element
**Space Complexity:** O(1) - Excluding output array
