# Remove Nth Node From End of List

## Problem Statement

Given the head of a linked list, remove the nth node from the end of the list and return its head.

## Constraints

- The number of nodes in the list is sz.
- 1 ≤ sz ≤ 30
- 0 ≤ Node.val ≤ 100
- 1 ≤ n ≤ sz

## Examples

### Example 1

**Input:** head = [1,2,3,4,5], n = 2
**Output:** [1,2,3,5]

### Example 2

**Input:** head = [1], n = 1
**Output:** []

### Example 3

**Input:** head = [1,2], n = 1
**Output:** [1]

## Solution Approach

Use two-pointer technique with a gap of n nodes between them. Move both pointers until the fast pointer reaches the end. The slow pointer will be at the node before the one to be removed.

**Time Complexity:** O(n) - Single pass through the list
**Space Complexity:** O(1) - Only constant extra space used