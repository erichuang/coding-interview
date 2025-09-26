# Merge Two Sorted Lists

## Problem Statement

You are given the heads of two sorted linked lists `list1` and `list2`.

Merge the two lists in a sorted manner and return the head of the new sorted linked list.

The list should be made by splicing together the nodes of the first two lists.

## Constraints

- The number of nodes in both lists is in the range [0, 50].
- -100 ≤ Node.val ≤ 100
- Both `list1` and `list2` are sorted in non-decreasing order.

## Examples

### Example 1

**Input:** list1 = [1,2,4], list2 = [1,3,4]
**Output:** [1,1,2,3,4,4]

### Example 2

**Input:** list1 = [], list2 = []
**Output:** []

### Example 3

**Input:** list1 = [], list2 = [0]
**Output:** [0]

## Solution Approach

Use two pointers to iterate through both lists simultaneously. Compare values and link the smaller node to the result list. Handle remaining nodes when one list is exhausted.

**Time Complexity:** O(n + m) - Where n and m are lengths of the two lists
**Space Complexity:** O(1) - Only constant extra space used