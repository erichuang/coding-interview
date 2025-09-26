# Reverse Bits

## Problem Statement

Reverse bits of a given 32 bits unsigned integer.

## Constraints

- The input must be a binary string of length 32

## Examples

### Example 1

**Input:** n = 00000010100101000001111010011100
**Output:** 964176192 (00111001011110000010100101000000)
**Explanation:** The input binary string 00000010100101000001111010011100 represents the unsigned integer 43261596, so return 964176192 which its binary representation is 00111001011110000010100101000000.

### Example 2

**Input:** n = 11111111111111111111111111111101
**Output:** 3221225471 (10111111111111111111111111111111)
**Explanation:** The input binary string 11111111111111111111111111111101 represents the unsigned integer 4294967293, so return 3221225471 which its binary representation is 10111111111111111111111111111111.

## Solution Approaches

### Approach 1: Bit by Bit

Process each bit from right to left, building result from left to right.

### Approach 2: Divide and Conquer

Use bit manipulation to swap larger chunks progressively.

### Approach 3: Lookup Table

Pre-compute reverse for byte values and combine.

**Time Complexity:** O(1) - Fixed 32 iterations or constant operations
**Space Complexity:** O(1) - Only using constant extra space
