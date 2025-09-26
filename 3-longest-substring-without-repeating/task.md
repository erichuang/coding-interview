# Longest Substring Without Repeating Characters

## Problem Statement

Given a string `s`, find the length of the longest substring without repeating characters.

## Constraints

- 0 ≤ s.length ≤ 5 * 10^4
- `s` consists of English letters, digits, symbols and spaces.

## Examples

### Example 1

**Input:** s = "abcabcbb"
**Output:** 3
**Explanation:** The answer is "abc", with the length of 3.

### Example 2

**Input:** s = "bbbbb"
**Output:** 1
**Explanation:** The answer is "b", with the length of 1.

### Example 3

**Input:** s = "pwwkew"
**Output:** 3
**Explanation:** The answer is "wke", with the length of 3.

### Example 4

**Input:** s = ""
**Output:** 0

## Solution Approach

Use sliding window technique with a hash map to track character positions. Maintain two pointers (left and right) and expand the window by moving the right pointer. When a repeating character is found, move the left pointer to skip the duplicate.

**Time Complexity:** O(n) - Single pass through the string
**Space Complexity:** O(min(m,n)) - Where m is the size of character set