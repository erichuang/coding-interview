# Minimum Window Substring

## Problem Statement

Given two strings `s` and `t` of lengths `m` and `n` respectively, return the minimum window substring of `s` such that every character in `t` (including duplicates) is included in the window. If there is no such window, return the empty string `""`.

The testcases will be generated such that the answer is unique.

## Constraints

- m == s.length
- n == t.length
- 1 ≤ m, n ≤ 10^5
- `s` and `t` consist of uppercase and lowercase English letters.

## Examples

### Example 1

**Input:** s = "ADOBECODEBANC", t = "ABC"
**Output:** "BANC"
**Explanation:** The minimum window substring "BANC" includes 'A', 'B', and 'C' from string t.

### Example 2

**Input:** s = "a", t = "a"
**Output:** "a"
**Explanation:** The entire string s is the minimum window.

### Example 3

**Input:** s = "a", t = "aa"
**Output:** ""
**Explanation:** Both 'a's from t must be included in the window.

## Solution Approach

Use sliding window with two pointers. Expand the right pointer to include characters until all characters from `t` are covered, then contract from left to minimize window size.

**Time Complexity:** O(m + n) - Each character visited at most twice
**Space Complexity:** O(m + n) - Hash maps for character counts