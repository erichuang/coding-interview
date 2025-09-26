# Linked List Cycle Detection

## Problem Statement

Given `head`, the head of a linked list, determine if the linked list has a cycle in it.

There is a cycle in a linked list if there is some node in the list that can be reached again by continuously following the `next` pointer. Internally, `pos` is used to denote the index of the node that tail's `next` pointer is connected to. Note that `pos` is not passed as a parameter.

Return `true` if there is a cycle in the linked list. Otherwise, return `false`.

## Constraints

- The number of the nodes in the list is in the range [0, 10^4].
- -10^5 ≤ Node.val ≤ 10^5
- pos is -1 or a valid index in the linked-list.

## Examples

### Example 1

**Input:** head = [3,2,0,-4], pos = 1
**Output:** true
**Explanation:** There is a cycle in the linked list, where the tail connects to the 1st node (0-indexed).

### Example 2

**Input:** head = [1,2], pos = 0
**Output:** true
**Explanation:** There is a cycle in the linked list, where the tail connects to the 0th node.

### Example 3

**Input:** head = [1], pos = -1
**Output:** false
**Explanation:** There is no cycle in the linked list.

## Solution Approach

Use Floyd's Cycle Detection Algorithm (tortoise and hare). Use two pointers moving at different speeds - if there's a cycle, they will eventually meet.

**Time Complexity:** O(n) - At most 2n steps in worst case
**Space Complexity:** O(1) - Only constant extra space used