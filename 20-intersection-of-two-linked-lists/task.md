# Intersection of Two Linked Lists

## Problem Statement

Given the heads of two singly linked-lists `headA` and `headB`, return the node at which the two lists intersect. If the two linked lists have no intersection at all, return `null`.

## Constraints

- The number of nodes of `listA` is in the `m`.
- The number of nodes of `listB` is in the `n`.
- 1 ≤ m, n ≤ 3 * 10^4
- 1 ≤ Node.val ≤ 10^5
- 0 ≤ skipA ≤ m
- 0 ≤ skipB ≤ n
- `intersectVal` is 0 if the two lists do not intersect.
- `intersectVal == listA[skipA] == listB[skipB]` if the two lists intersect.

## Examples

### Example 1

**Input:** intersectVal = 8, listA = [4,1,8,4,5], listB = [5,6,1,8,4,5], skipA = 2, skipB = 3
**Output:** Intersected at '8'

### Example 2

**Input:** intersectVal = 2, listA = [1,9,1,2,4], listB = [3,2,4], skipA = 3, skipB = 1
**Output:** Intersected at '2'

### Example 3

**Input:** intersectVal = 0, listA = [2,6,4], listB = [1,5], skipA = 3, skipB = 2
**Output:** No intersection

## Solution Approach

Use two pointers that traverse both lists. When a pointer reaches the end of one list, redirect it to the head of the other list. They will meet at the intersection point or both become null.

**Time Complexity:** O(m + n) - Each pointer traverses both lists once
**Space Complexity:** O(1) - Only constant extra space used