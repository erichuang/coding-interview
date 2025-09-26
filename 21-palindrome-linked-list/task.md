# Palindrome Linked List

## Problem Description

Given the head of a singly linked list, return `true` if it is a palindrome or `false` otherwise.

## Constraints

- The number of nodes in the list is in the range `[1, 10^5]`
- `0 <= Node.val <= 9`

## Examples

### Example 1
```
Input: head = [1,2,2,1]
Output: true
```

### Example 2
```
Input: head = [1,2]
Output: false
```

## Approach

1. **Two-Pointer + Reverse**: Find the middle of the list using fast/slow pointers, reverse the second half, then compare both halves
2. **Space-Optimized**: O(1) space by reversing in-place
3. **Alternative**: Use a stack to store first half values (O(n) space)

### Algorithm Steps
1. Use fast and slow pointers to find the middle of the linked list
2. Reverse the second half of the linked list
3. Compare the first half with the reversed second half
4. Optionally restore the original list structure
5. Return the result

## Time Complexity
- O(n) where n is the number of nodes

## Space Complexity
- O(1) constant space solution