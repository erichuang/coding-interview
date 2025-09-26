# Binary Tree Inorder Traversal

## Problem Description

Given the root of a binary tree, return the inorder traversal of its nodes' values.

## Constraints

- The number of nodes in the tree is in the range `[0, 100]`
- `-100 <= Node.val <= 100`

## Examples

### Example 1

```text
Input: root = [1,null,2,3]
Output: [1,3,2]
```

### Example 2

```text
Input: root = []
Output: []
```

### Example 3

```text
Input: root = [1]
Output: [1]
```

## Approach

### Method 1: Recursive

1. **Base Case**: If root is null, return
2. **Recursive Case**:
   - Traverse left subtree
   - Process current node
   - Traverse right subtree
3. **Time Complexity**: O(n)
4. **Space Complexity**: O(h) where h is height of tree

### Method 2: Iterative with Stack

1. **Stack-based simulation** of recursion
2. **Push left nodes** until null is reached
3. **Pop and process** node, then move to right subtree
4. **Time Complexity**: O(n)
5. **Space Complexity**: O(n)

### Method 3: Morris Traversal (Advanced)

1. **Threaded Binary Tree**: Create temporary links to enable O(1) space
2. **No extra space** for recursion or stack
3. **Time Complexity**: O(n)
4. **Space Complexity**: O(1)

### Algorithm Steps (Iterative)

1. Initialize empty stack and result list
2. Start from root
3. While stack is not empty or current node is not null:
   - Push all left nodes to stack
   - Pop node, add to result, move to right child
4. Return result list

## Time Complexity

- O(n) where n is the number of nodes in the tree

## Space Complexity

- Recursive: O(h) where h is the height of the tree
- Iterative: O(n) for the stack
- Morris: O(1) constant space
