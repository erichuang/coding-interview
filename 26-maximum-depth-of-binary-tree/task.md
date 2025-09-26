# Maximum Depth of Binary Tree

## Problem Description

Given the root of a binary tree, return its maximum depth.

A binary tree's maximum depth is the number of nodes along the longest path from the root node down to the farthest leaf node.

## Constraints

- The number of nodes in the tree is in the range `[0, 10^4]`
- `-100 <= Node.val <= 100`

## Examples

### Example 1

```text
Input: root = [3,9,20,null,null,15,7]
Output: 3
```

### Example 2

```text
Input: root = [1,null,2]
Output: 2
```

## Approach

### Method 1: Recursive (DFS)

1. **Base Case**: If root is null, return 0
2. **Recursive Case**: Return 1 + max(left_depth, right_depth)
3. **Time Complexity**: O(n)
4. **Space Complexity**: O(h) where h is height of tree

### Method 2: Iterative (BFS)

1. **Level-order traversal** using queue
2. **Count levels** as we traverse
3. **Time Complexity**: O(n)
4. **Space Complexity**: O(w) where w is maximum width

### Method 3: Iterative (DFS with Stack)

1. **Stack-based DFS** with depth tracking
2. **Track maximum depth** encountered
3. **Time Complexity**: O(n)
4. **Space Complexity**: O(n)

### Algorithm Steps (Recursive)

1. If root is null, return 0
2. Recursively calculate left subtree depth
3. Recursively calculate right subtree depth
4. Return 1 + maximum of left and right depths

## Time Complexity

- O(n) where n is the number of nodes in the tree

## Space Complexity

- Recursive: O(h) where h is the height of the tree
- BFS: O(w) where w is the maximum width of the tree
- DFS Iterative: O(n) for the stack
