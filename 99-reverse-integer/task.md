# Reverse Integer

## Problem Statement

Given a signed 32-bit integer `x`, return `x` with its digits reversed. If reversing `x` causes the value to go outside the signed 32-bit integer range [-2^31, 2^31 - 1], then return 0.

**Assume the environment does not allow you to store 64-bit integers (signed or unsigned).**

## Constraints

- -2^31 ≤ x ≤ 2^31 - 1

## Examples

### Example 1

**Input:** x = 123
**Output:** 321

### Example 2

**Input:** x = -123
**Output:** -321

### Example 3

**Input:** x = 120
**Output:** 21

## Solution Approach

Use mathematical approach with overflow detection:

1. **Handle sign**: Track if input is negative
2. **Reverse digits**: Extract digits from right to left using modulo and division
3. **Overflow check**: Before adding each digit, check if result would overflow
4. **Return result**: Apply sign and return, or 0 if overflow detected

**Key insight**: Check overflow before it happens by comparing with INT_MAX/10.

**Time Complexity:** O(log x) - Number of digits in x
**Space Complexity:** O(1) - Only using constant extra variables
