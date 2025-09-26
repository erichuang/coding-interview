# Factorial Trailing Zeroes

## Problem Statement

Given an integer `n`, return the number of trailing zeroes in `n!`.

Note that `n! = n × (n - 1) × (n - 2) × ... × 3 × 2 × 1`.

## Constraints

- 0 ≤ n ≤ 10^4

## Examples

### Example 1

**Input:** n = 3
**Output:** 0
**Explanation:** 3! = 6, no trailing zero.

### Example 2

**Input:** n = 5
**Output:** 1
**Explanation:** 5! = 120, one trailing zero.

### Example 3

**Input:** n = 0
**Output:** 0

## Solution Approach

**Key insight**: Trailing zeroes are created by factors of 10, which come from 2 × 5. Since there are always more factors of 2 than 5 in n!, we only need to count factors of 5.

### Count factors of 5 in n factorial

1. **Direct multiples of 5**: n/5
2. **Multiples of 25 (5²)**: n/25 (contribute extra factor of 5)
3. **Multiples of 125 (5³)**: n/125 (contribute another extra factor)
4. **Continue for all powers of 5**

**Formula**: ⌊n/5⌋ + ⌊n/25⌋ + ⌊n/125⌋ + ⌊n/625⌋ + ...

**Time Complexity:** O(log₅ n) - Number of powers of 5 ≤ n
**Space Complexity:** O(1) - Only using constant extra variables
