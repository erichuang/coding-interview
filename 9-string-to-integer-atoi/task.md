# String to Integer (atoi)

## Problem Statement

Implement the `myAtoi(string s)` function, which converts a string to a 32-bit signed integer (similar to C/C++'s `atoi` function).

## Algorithm

1. Read in and ignore any leading whitespace
2. Check if the next character is '-' or '+'. Read this character if it is either
3. Read the next characters until the next non-digit character or end of input. Ignore all other characters
4. Convert these digits into an integer. If no digits were read, return 0
5. If the integer is out of 32-bit signed integer range [-2^31, 2^31 - 1], clamp it to this range

## Constraints

- 0 ≤ s.length ≤ 200
- s consists of English letters (lower-case and upper-case), digits (0-9), ' ', '+', '-', and '.'

## Examples

### Example 1

**Input:** s = "42"
**Output:** 42

### Example 2

**Input:** s = "   -42"
**Output:** -42

### Example 3

**Input:** s = "4193 with words"
**Output:** 4193

### Example 4

**Input:** s = "words and 987"
**Output:** 0

## Solution Approach

Follow the algorithm step by step with careful handling of edge cases and integer overflow.

**Time Complexity:** O(n) - Single pass through string
**Space Complexity:** O(1) - Only constant extra space