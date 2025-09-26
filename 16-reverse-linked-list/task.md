# Reverse Linked List

## Problem Statement

Given the head of a singly linked list, reverse the list, and return the reversed list.

## Constraints

- The number of nodes in the list is the range [0, 5000].
- -5000 ≤ Node.val ≤ 5000

## Examples

### Example 1

**Input:** head = [1,2,3,4,5]
**Output:** [5,4,3,2,1]

### Example 2

**Input:** head = [1,2]
**Output:** [2,1]

### Example 3

**Input:** head = []
**Output:** []

## Solution Approach

Use iterative approach with three pointers: prev, current, and next. For each node, reverse the pointer direction and move all pointers forward.

**Time Complexity:** O(n) - Visit each node once
**Space Complexity:** O(1) - Only constant extra space used