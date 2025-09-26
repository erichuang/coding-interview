# Kth Smallest Element in BST

## Problem Description

Given the root of a binary search tree and an integer `k`, return the `kth` smallest value (1-indexed) in the tree.

## Examples

### Example 1

```text
Input: root = [3,1,4,null,2], k = 1
Output: 1
```

### Example 2

```text
Input: root = [5,3,6,2,4,null,null,1], k = 3
Output: 3
```

## Constraints

- The number of nodes in the tree is `n`.
- `1 <= k <= n <= 10^4`
- `0 <= Node.val <= 10^4`

## Approaches

### Approach 1: Inorder Traversal (Recursive)

- Use inorder traversal to visit nodes in sorted order
- Stop when we reach the kth element
- Time: O(H + k), Space: O(H) where H is height

### Approach 2: Inorder Traversal (Iterative)

- Use stack-based inorder traversal
- Count elements as we process them
- Time: O(H + k), Space: O(H)

### Approach 3: Morris Traversal

- Perform inorder traversal without extra space
- Use threading technique to navigate
- Time: O(n), Space: O(1)

### Approach 4: Augmented BST (Follow-up)

- Store count of nodes in each subtree
- Navigate based on subtree sizes
- Time: O(H), Space: O(1) for query (O(n) preprocessing)
