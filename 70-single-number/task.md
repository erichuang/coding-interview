# 70. Single Number

## Problem Statement

Given a non-empty array of integers `nums`, every element appears twice except for one. Find that single one.

You must implement a solution with a linear runtime complexity and use only constant extra space.

## Examples

### Example 1

```text
Input: nums = [2,2,1]
Output: 1
```

### Example 2

```text
Input: nums = [4,1,2,1,2]
Output: 4
```

### Example 3

```text
Input: nums = [1]
Output: 1
```

## Constraints

- `1 <= nums.length <= 3 * 10^4`
- `-3 * 10^4 <= nums[i] <= 3 * 10^4`
- Each element in the array appears twice except for one element which appears only once

## Solution Approaches

### Approach 1: XOR Operation (Optimal)

Using the XOR bitwise operation property:

- `a ^ a = 0` (any number XORed with itself equals 0)
- `a ^ 0 = a` (any number XORed with 0 equals itself)
- XOR is commutative and associative

By XORing all elements, duplicate numbers cancel out, leaving only the single number.

**Time Complexity:** O(n)
**Space Complexity:** O(1)

### Approach 2: Hash Set

Track seen numbers in a set:

- Add numbers not yet seen
- Remove numbers already seen
- The remaining number is the single one

**Time Complexity:** O(n)
**Space Complexity:** O(n)

### Approach 3: Mathematical Approach

Use the formula: `2 * sum(unique_numbers) - sum(all_numbers) = single_number`

**Time Complexity:** O(n)
**Space Complexity:** O(n) for the set of unique numbers
