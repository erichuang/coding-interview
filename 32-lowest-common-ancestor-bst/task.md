# Lowest Common Ancestor of a Binary Search Tree

## Problem Statement

Given a binary search tree (BST), find the lowest common ancestor (LCA) of two given nodes in the BST.

According to the definition of LCA on Wikipedia: "The lowest common ancestor is defined between two nodes `p` and `q` as the lowest node in `T` that has both `p` and `q` as descendants (where we allow **a node to be a descendant of itself**)."

## Examples

### Example 1

```text
Input: root = [6,2,8,0,4,7,9,null,null,3,5], p = 2, q = 8
Output: 6
Explanation: The LCA of nodes 2 and 8 is 6.
        6
      /   \
     2     8
   /  \   /  \
  0    4 7    9
      / \
     3   5
```

### Example 2

```text
Input: root = [6,2,8,0,4,7,9,null,null,3,5], p = 2, q = 4
Output: 2
Explanation: The LCA of nodes 2 and 4 is 2, since a node can be a descendant of itself.
```

### Example 3

```text
Input: root = [2,1], p = 2, q = 1
Output: 2
```

## Constraints

- The number of nodes in the tree is in the range `[2, 10^5]`
- `-10^9 <= Node.val <= 10^9`
- All `Node.val` are **unique**
- `p != q`
- `p` and `q` will exist in the BST

## Solution Approaches

### Approach 1: Recursive BST Property (Optimal)

Leverage BST property where left subtree < root < right subtree.

**Time Complexity:** O(h) where h is the height of the tree
**Space Complexity:** O(n) for recursion stack

### Approach 2: Iterative BST Property

Use iterative approach with BST property for space optimization.

**Time Complexity:** O(n)
**Space Complexity:** O(1)

### Approach 3: Path Finding

Find paths to both nodes and compare to find LCA.

**Time Complexity:** O(n)
**Space Complexity:** O(n) for storing paths

## Key Insights

1. **BST Property**: For any node, all nodes in left subtree are smaller, all nodes in right subtree are larger
2. **LCA Conditions**:
   - If both `p` and `q` are smaller than current node, LCA is in left subtree
   - If both `p` and `q` are larger than current node, LCA is in right subtree
   - Otherwise, current node is the LCA
3. **Split Point**: LCA is the first node where `p` and `q` split into different subtrees
4. A node can be ancestor of itself

## Algorithm Steps

1. Start from root
2. Compare values of `p` and `q` with current node:
   - If both are smaller, go left
   - If both are larger, go right
   - If they split (one smaller, one larger) or one equals current, current is LCA
3. Return the LCA node

## Tags

- Tree
- Depth-First Search
- Binary Search Tree
- Binary Tree
