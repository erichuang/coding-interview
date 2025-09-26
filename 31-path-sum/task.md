# Path Sum

## Problem Statement

Given the root of a binary tree and an integer `targetSum`, return `true` if the tree has a **root-to-leaf** path such that adding up all the values along the path equals `targetSum`.

A **leaf** is a node with no children.

## Examples

### Example 1

```text
Input: root = [5,4,8,11,null,13,4,7,2,null,null,null,1], targetSum = 22
Output: true
Explanation: The root-to-leaf path with the target sum is shown.
      5
     / \
    4   8
   /   / \
  11  13  4
 / \      \
7   2      1
Path: 5 -> 4 -> 11 -> 2 = 22
```

### Example 2

```text
Input: root = [1,2,3], targetSum = 5
Output: false
Explanation: There are two root-to-leaf paths in the tree:
(1 --> 2): The sum is 3.
(1 --> 3): The sum is 4.
There is no root-to-leaf path with sum = 5.
```

### Example 3

```text
Input: root = [], targetSum = 0
Output: false
Explanation: Since the tree is empty, there are no root-to-leaf paths.
```

## Constraints

- The number of nodes in the tree is in the range `[0, 5000]`
- `-1000 <= Node.val <= 1000`
- `-1000 <= targetSum <= 1000`

## Solution Approaches

### Approach 1: Recursive DFS (Optimal)

Use recursive depth-first search to check all root-to-leaf paths.

**Time Complexity:** O(n) where n is the number of nodes
**Space Complexity:** O(h) where h is the height of the tree (recursion stack)

### Approach 2: Iterative DFS with Stack

Use iterative approach with stack to track paths and sums.

**Time Complexity:** O(n)
**Space Complexity:** O(n) for stack

### Approach 3: BFS with Queue

Use breadth-first search with queue to track nodes and running sums.

**Time Complexity:** O(n)
**Space Complexity:** O(w) where w is the maximum width of the tree

## Key Insights

1. Must check **root-to-leaf** paths only (not partial paths)
2. A leaf node has no left and right children
3. Subtract current node value from target and check children
4. Base case: leaf node with remaining sum equal to node value
5. Empty tree has no paths, so return false

## Algorithm Steps

1. Handle base case: empty tree returns false
2. For each node, subtract its value from target sum
3. If it's a leaf node, check if remaining sum equals zero
4. Recursively check left and right subtrees with updated sum
5. Return true if any path equals target sum

## Tags

- Tree
- Depth-First Search
- Binary Tree
