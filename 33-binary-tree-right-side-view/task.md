# Binary Tree Right Side View

## Problem Statement

Given the root of a binary tree, imagine yourself standing on the **right side** of it, return the values of the nodes you can see ordered from top to bottom.

## Examples

### Example 1

```text
Input: root = [1,2,3,null,5,null,4]
Output: [1,3,4]
Explanation:
   1            <---
 /   \
2     3         <---
 \     \
  5     4       <---
```

### Example 2

```text
Input: root = [1,null,3]
Output: [1,3]
```

### Example 3

```text
Input: root = []
Output: []
```

## Constraints

- The number of nodes in the tree is in the range `[0, 100]`
- `-100 <= Node.val <= 100`

## Solution Approaches

### Approach 1: Level Order Traversal (BFS) - Optimal for Space

Use BFS to traverse level by level and pick the rightmost node at each level.

**Time Complexity:** O(n) where n is the number of nodes
**Space Complexity:** O(w) where w is the maximum width of the tree

### Approach 2: Reverse Preorder Traversal (DFS) - Optimal for Time

Use DFS with Root → Right → Left traversal to visit rightmost nodes first.

**Time Complexity:** O(n)
**Space Complexity:** O(h) where h is the height of the tree

### Approach 3: Level Order with Tracking

Use level order traversal while tracking level information explicitly.

**Time Complexity:** O(n)
**Space Complexity:** O(w)

## Key Insights

1. **Right Side View**: Only the rightmost node at each level is visible
2. **BFS Approach**: Process nodes level by level, take the last (rightmost) node
3. **DFS Approach**: Use Root → Right → Left order, take first node encountered at each level
4. **Level Tracking**: Keep track of current level to know when we've seen a level's rightmost node
5. **Empty Tree**: Return empty list for null root

## Algorithm Steps

### BFS Approach

1. Use queue for level order traversal
2. For each level, process all nodes and keep track of the last one
3. Add the rightmost node value to result

### DFS Approach

1. Use recursive DFS with Root → Right → Left order
2. Track current level and result list length
3. First node encountered at each level is the rightmost visible node

## Tags

- Tree
- Depth-First Search
- Breadth-First Search
- Binary Tree
