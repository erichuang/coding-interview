# Longest Palindromic Substring

## Problem Statement

Given a string `s`, return the longest palindromic substring in `s`.

## Constraints

- 1 ≤ s.length ≤ 1000
- `s` consist of only digits and English letters.

## Examples

### Example 1

**Input:** s = "babad"
**Output:** "bab"
**Explanation:** "aba" is also a valid answer.

### Example 2

**Input:** s = "cbbd"
**Output:** "bb"

## Solution Approach

Use expand around centers technique. For each character (and between characters for even-length palindromes), expand outward while characters match. Track the longest palindrome found.

**Time Complexity:** O(n²) - For each center, expand up to n characters
**Space Complexity:** O(1) - Only constant extra space used