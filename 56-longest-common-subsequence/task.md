# Longest Common Subsequence

## Problem Statement

Given two strings `text1` and `text2`, return the length of their longest common subsequence. If there is no common subsequence, return 0.

A subsequence of a string is a new string generated from the original string with some characters (can be none) deleted without changing the relative order of the remaining characters.

A common subsequence of two strings is a subsequence that is common to both strings.

## Constraints

- 1 ≤ text1.length, text2.length ≤ 1000
- text1 and text2 consist of only lowercase English characters.

## Examples

### Example 1

**Input:** text1 = "abcde", text2 = "ace"
**Output:** 3
**Explanation:** The longest common subsequence is "ace" and its length is 3.

### Example 2

**Input:** text1 = "abc", text2 = "abc"
**Output:** 3
**Explanation:** The longest common subsequence is "abc" and its length is 3.

### Example 3

**Input:** text1 = "abc", text2 = "def"
**Output:** 0
**Explanation:** There is no such common subsequence, so the result is 0.

## Solution Approach

This is a classic dynamic programming problem. We build a 2D DP table where `dp[i][j]` represents the length of LCS of first `i` characters of `text1` and first `j` characters of `text2`.

**Recurrence Relation:**

- If `text1[i-1] == text2[j-1]`: `dp[i][j] = 1 + dp[i-1][j-1]`
- Otherwise: `dp[i][j] = max(dp[i-1][j], dp[i][j-1])`

**Time Complexity:** O(m × n) where m and n are lengths of the strings
**Space Complexity:** O(m × n), can be optimized to O(min(m, n))
