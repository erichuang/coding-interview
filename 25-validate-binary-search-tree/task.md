# Validate Binary Search Tree

## Problem Statement

Given the root of a binary tree, determine if it is a valid binary search tree (BST).

A valid BST is defined as follows:

- The left subtree of a node contains only nodes with keys **less than** the node's key.
- The right subtree of a node contains only nodes with keys **greater than** the node's key.
- Both the left and right subtrees must also be binary search trees.

## Examples

### Example 1

```text
Input: root = [2,1,3]
    2
   / \
  1   3
Output: true
```

### Example 2

```text
Input: root = [5,1,4,null,null,3,6]
    5
   / \
  1   4
     / \
    3   6
Output: false
Explanation: The root node's value is 5 but its right child's value is 4.
```

### Example 3

```text
Input: root = [2,2,2]
    2
   / \
  2   2
Output: false
Explanation: Left child has value equal to root, which violates BST property.
```

## Constraints

- The number of nodes in the tree is in the range `[1, 10^4]`
- `-2^31 <= Node.val <= 2^31 - 1`

## Solution Approaches

### Approach 1: Recursive with Min/Max Bounds (Optimal)

Recursively validate each node by maintaining valid range bounds.

**Time Complexity:** O(n) where n is the number of nodes
**Space Complexity:** O(h) where h is the height of the tree (recursion stack)

### Approach 2: Inorder Traversal

Use inorder traversal to check if values are in strictly increasing order.

**Time Complexity:** O(n)
**Space Complexity:** O(n) for recursion or O(n) for iterative with stack

### Approach 3: Iterative with Stack

Use iterative approach with explicit stack to validate BST property.

**Time Complexity:** O(n)
**Space Complexity:** O(n)

## Key Insights

1. For each node, there's a valid range `(min, max)` that its value must fall within
2. Root node can have any value, so initially `min = -∞, max = +∞`
3. For left child: `max` becomes parent's value, `min` stays the same
4. For right child: `min` becomes parent's value, `max` stays the same
5. Inorder traversal of a valid BST produces a strictly increasing sequence

## Tags

- Tree
- Depth-First Search
- Binary Search Tree
- Binary Tree
