# Decode Ways

## Problem Description

A message containing letters from `A-Z` can be **encoded** into numbers using the following mapping:

```
'A' -> "1"
'B' -> "2"
...
'Z' -> "26"
```

To **decode** an encoded message, all the digits must be grouped then mapped back into letters using the reverse of the mapping above (there may be multiple ways). For example, `"11106"` can be mapped into:

- `"AAJF"` with the grouping `(1 1 10 6)`
- `"KJF"` with the grouping `(11 10 6)`

Note that the grouping `(1 11 06)` is invalid because `"06"` cannot be mapped into `'F'` since `"6"` is different from `"06"`.

Given a string `s` containing only digits, return the number of ways to decode it.

The test cases are generated so that the answer fits in a 32-bit integer.

## Constraints

- `1 <= s.length <= 100`
- `s` contains only digits and may contain leading zeros

## Examples

### Example 1
```
Input: s = "12"
Output: 2
Explanation: "12" could be decoded as "AB" (1 2) or "L" (12).
```

### Example 2
```
Input: s = "226"
Output: 3
Explanation: "226" could be decoded as "BZ" (2 26), "VF" (22 6), or "BBF" (2 2 6).
```

### Example 3
```
Input: s = "06"
Output: 0
Explanation: "06" cannot be mapped to "F" because of the leading zero ("6" is different from "06").
```

## Solution Approaches

### Approach 1: Dynamic Programming (Bottom-Up)
Use DP where `dp[i]` represents the number of ways to decode the substring `s[0:i]`.

**Algorithm:**
1. Initialize `dp` array with size `n + 1`
2. Set `dp[0] = 1` (empty string has one way to decode)
3. Set `dp[1] = 1` if `s[0] != '0'`, else `dp[1] = 0`
4. For each position `i` from 2 to `n`:
   - If single digit `s[i-1]` is valid (1-9): `dp[i] += dp[i-1]`
   - If two digits `s[i-2:i]` is valid (10-26): `dp[i] += dp[i-2]`

**Time Complexity:** O(n)
**Space Complexity:** O(n)

### Approach 2: Space-Optimized DP
Since we only need the previous two values, optimize space to O(1).

**Algorithm:**
1. Use two variables `prev2` and `prev1` instead of full array
2. Apply same logic as above
3. Update variables for next iteration

**Time Complexity:** O(n)
**Space Complexity:** O(1)

### Approach 3: Recursion with Memoization
Top-down approach using recursive function with memoization.

**Algorithm:**
1. Define recursive function `decode(index)` that returns ways to decode from `index` onwards
2. Base cases: `index == len(s)` returns 1, invalid characters return 0
3. Try single digit and two-digit decodings recursively
4. Memoize results to avoid redundant calculations

**Time Complexity:** O(n)
**Space Complexity:** O(n) for memoization

### Key Insights
- Similar to Fibonacci sequence but with conditions
- Must handle edge cases: leading zeros, invalid two-digit numbers
- Valid single digits: 1-9 (not 0)
- Valid two digits: 10-26
- The recurrence relation: `dp[i] = dp[i-1] + dp[i-2]` (when both are valid)