# Single Number

## Problem Statement

Given a non-empty array of integers `nums`, every element appears twice except for one. Find that single one.

You must implement a solution with a linear runtime complexity and use only constant extra space.

## Constraints

- 1 ≤ nums.length ≤ 3 × 10^4
- -3 × 10^4 ≤ nums[i] ≤ 3 × 10^4
- Each element in the array appears twice except for one element which appears only once.

## Examples

### Example 1

**Input:** nums = [2,2,1]
**Output:** 1

### Example 2

**Input:** nums = [4,1,2,1,2]
**Output:** 4

### Example 3

**Input:** nums = [1]
**Output:** 1

## Solution Approach

Use XOR bit manipulation:

**Key insight**: XOR has the property that `a ⊕ a = 0` and `a ⊕ 0 = a`

When we XOR all numbers together:

- Pairs of identical numbers cancel out (become 0)
- Only the single number remains

**Mathematical proof**:

- XOR is commutative: `a ⊕ b = b ⊕ a`
- XOR is associative: `(a ⊕ b) ⊕ c = a ⊕ (b ⊕ c)`
- Identity: `a ⊕ 0 = a`
- Self-inverse: `a ⊕ a = 0`

**Time Complexity:** O(n) - Single pass through array
**Space Complexity:** O(1) - Only using one variable
