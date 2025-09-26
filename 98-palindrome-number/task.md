# Palindrome Number

## Problem Statement

Given an integer `x`, return `true` if `x` is a palindrome, and `false` otherwise.

## Constraints

- -2^31 ≤ x ≤ 2^31 - 1

## Examples

### Example 1

**Input:** x = 121
**Output:** true
**Explanation:** 121 reads as 121 from left to right and from right to left.

### Example 2

**Input:** x = -121
**Output:** false
**Explanation:** From left to right, it reads -121. From right to left, it becomes 121-. Therefore it is not a palindrome.

### Example 3

**Input:** x = 10
**Output:** false
**Explanation:** Reads 01 from right to left. Therefore it is not a palindrome.

## Solution Approaches

### Approach 1: String Conversion

Convert to string and compare with reverse.

### Approach 2: Mathematical Reversal

Reverse the entire number mathematically and compare.

### Approach 3: Half Reversal (Optimal)

Only reverse half the digits to optimize space and time.

**Time Complexity:** O(log n) - Number of digits in the input
**Space Complexity:** O(1) - Constant space for mathematical approach
