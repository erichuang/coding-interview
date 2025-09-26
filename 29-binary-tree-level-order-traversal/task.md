# Binary Tree Level Order Traversal

## Problem Statement

Given the root of a binary tree, return the level order traversal of its nodes' values. (i.e., from left to right, level by level).

## Examples

### Example 1

```text
Input: root = [3,9,20,null,null,15,7]
    3
   / \
  9  20
    /  \
   15   7
Output: [[3],[9,20],[15,7]]
```

### Example 2

```text
Input: root = [1]
Output: [[1]]
```

### Example 3

```text
Input: root = []
Output: []
```

## Constraints

- The number of nodes in the tree is in the range `[0, 2000]`
- `-1000 <= Node.val <= 1000`

## Solution Approaches

### Approach 1: BFS with Queue (Optimal)

Use breadth-first search with a queue to traverse level by level.

**Time Complexity:** O(n) where n is the number of nodes
**Space Complexity:** O(w) where w is the maximum width of the tree

### Approach 2: DFS with Level Tracking

Use depth-first search while tracking the level of each node.

**Time Complexity:** O(n)
**Space Complexity:** O(h) where h is the height of the tree

### Approach 3: Iterative BFS with Level Separation

Use two queues or size tracking to separate levels explicitly.

**Time Complexity:** O(n)
**Space Complexity:** O(n)

## Key Insights

1. BFS naturally processes nodes level by level
2. Track the number of nodes at each level to group them correctly
3. Queue helps maintain the order of processing from left to right
4. DFS can also work by tracking depth and organizing results by level
5. Empty tree returns empty result

## Tags

- Tree
- Breadth-First Search
- Binary Tree
