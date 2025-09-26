# Happy Number

## Problem Statement

Write an algorithm to determine if a number `n` is happy.

A **happy number** is a number defined by the following process:

- Starting with any positive integer, replace the number by the sum of the squares of its digits.
- Repeat the process until the number equals 1 (where it will stay), or it **loops endlessly in a cycle** which does not include 1.
- Those numbers for which this process **ends in 1** are happy.

Return `true` if `n` is a happy number, and `false` if not.

## Constraints

- 1 <= n <= 2^31 - 1

## Examples

### Example 1

**Input:** n = 19
**Output:** true
**Explanation:**

- 1² + 9² = 82
- 8² + 2² = 68
- 6² + 8² = 100
- 1² + 0² + 0² = 1

### Example 2

**Input:** n = 2
**Output:** false

## Solution Approach

The key insight is that we need to detect cycles in the sequence. If we encounter a number we've seen before, we're in a cycle and the number is not happy.

### Approach 1: Hash Set

Track all seen numbers in a set. If we encounter a number already in the set, we found a cycle.

**Algorithm:**

1. Create a set to track seen numbers
2. While n != 1:
   - If n is already in the set, return false (cycle detected)
   - Add n to the set
   - Calculate next n as sum of squares of digits
3. Return true if n == 1

### Approach 2: Floyd's Cycle Detection (Two Pointers)

Use slow and fast pointers to detect cycles without extra space.

**Algorithm:**

1. Use two pointers: slow moves one step, fast moves two steps
2. If they meet and it's not 1, there's a cycle
3. If either reaches 1, the number is happy

**Time Complexity:** O(log n) - Limited by the number of digits and cycle detection
**Space Complexity:**

- Hash Set: O(log n) - For storing seen numbers
- Two Pointers: O(1) - Constant space
