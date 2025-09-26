# Partition Labels

## Problem Statement

You are given a string `s`. We want to partition this string into as many parts as possible so that each letter appears in at most one part.

Note that the partition is done so that after concatenating all the parts in order, the resultant string should be the original string.

Return a list of integers representing the size of these parts.

## Constraints

- 1 ≤ s.length ≤ 500
- s consists of lowercase English letters.

## Examples

### Example 1

**Input:** s = "ababcbacadefegdehijhklij"
**Output:** [9,7,8]
**Explanation:**

```text
The partition is "ababcbaca", "defegde", "hijhklij".
This is a partition so that each letter appears in at most one part.
A partition like "ababcbacadefegde", "hijhklij" is incorrect, because it splits s into less parts.
```

### Example 2

**Input:** s = "eccbbbbdec"
**Output:** [10]

## Solution Approach

Use greedy approach with two passes:

1. **First pass**: Record the last occurrence index of each character
2. **Second pass**: Iterate through string and extend current partition:
   - Track the furthest index any character in current partition reaches
   - When current index equals the furthest index, we can end this partition
   - Start a new partition from the next character

**Time Complexity:** O(n) - Two linear passes through the string
**Space Complexity:** O(1) - Fixed size array for 26 lowercase letters
