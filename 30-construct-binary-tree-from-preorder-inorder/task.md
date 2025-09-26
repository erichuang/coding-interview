# Construct Binary Tree from Preorder and Inorder Traversal

## Problem Statement

Given two integer arrays `preorder` and `inorder` where `preorder` is the preorder traversal of a binary tree and `inorder` is the inorder traversal of the same tree, construct and return the binary tree.

## Examples

### Example 1

```text
Input: preorder = [3,9,20,15,7], inorder = [9,3,15,20,7]
Output: [3,9,20,null,null,15,7]
    3
   / \
  9  20
    /  \
   15   7
```

### Example 2

```text
Input: preorder = [-1], inorder = [-1]
Output: [-1]
```

## Constraints

- `1 <= preorder.length <= 3000`
- `inorder.length == preorder.length`
- `-3000 <= preorder[i], inorder[i] <= 3000`
- `preorder` and `inorder` consist of **unique** values
- Each value of `inorder` also appears in `preorder`
- `preorder` is **guaranteed** to be the preorder traversal of the tree
- `inorder` is **guaranteed** to be the inorder traversal of the tree

## Solution Approaches

### Approach 1: Recursive with HashMap (Optimal)

Use recursive approach with HashMap for O(1) inorder index lookup.

**Time Complexity:** O(n) where n is the number of nodes
**Space Complexity:** O(n) for HashMap and recursion stack

### Approach 2: Recursive without HashMap

Use recursive approach with linear search for inorder index.

**Time Complexity:** O(n²) in worst case
**Space Complexity:** O(h) where h is the height of the tree

### Approach 3: Iterative with Stack

Use iterative approach with stack to simulate recursion.

**Time Complexity:** O(n)
**Space Complexity:** O(n) for stack and HashMap

## Key Insights

1. **Preorder traversal**: Root → Left → Right
2. **Inorder traversal**: Left → Root → Right
3. First element in preorder is always the root
4. In inorder, elements before root are left subtree, after root are right subtree
5. Use HashMap to quickly find root position in inorder array
6. Recursively build left and right subtrees with appropriate array slices

## Algorithm Steps

1. Create HashMap for inorder array indices for O(1) lookup
2. Use recursive helper function with array bounds
3. For each recursive call:
   - Take next element from preorder as root
   - Find root position in inorder array
   - Recursively build left subtree (left portion of inorder)
   - Recursively build right subtree (right portion of inorder)

## Tags

- Array
- Hash Table
- Divide and Conquer
- Tree
- Binary Tree
