# Number of 1 Bits

## Problem Statement

Write a function that takes the binary representation of a positive integer and returns the number of set bits it has (also known as the Hamming weight).

## Constraints

- 1 ≤ n ≤ 2^31 - 1

## Examples

### Example 1

**Input:** n = 11
**Output:** 3
**Explanation:** The input binary string 1011 has a total of three set bits.

### Example 2

**Input:** n = 128
**Output:** 1
**Explanation:** The input binary string 10000000 has a total of one set bit.

### Example 3

**Input:** n = 2147483645
**Output:** 30
**Explanation:** The input binary string 01111111111111111111111111111101 has a total of thirty set bits.

## Solution Approaches

### Approach 1: Bit Manipulation with AND

Check each bit using `n & 1`, then right shift `n`.

### Approach 2: Brian Kernighan's Algorithm

Use `n & (n-1)` to turn off the rightmost set bit in each iteration.
**Key insight**: `n & (n-1)` removes the lowest set bit from n.

### Approach 3: Built-in Function

Use language built-in population count functions.

**Time Complexity:**

- Approach 1: O(log n) - Check each bit position
- Approach 2: O(k) where k is number of set bits
- Approach 3: O(1) - Hardware instruction

**Space Complexity:** O(1) - All approaches use constant space
