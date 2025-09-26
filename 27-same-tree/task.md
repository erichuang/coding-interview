# Same Tree

## Problem Description

Given the roots of two binary trees `p` and `q`, write a function to check if they are the same or not.

Two binary trees are considered the same if they are structurally identical, and the nodes have the same value.

## Constraints

- The number of nodes in both trees is in the range `[0, 100]`
- `-10^4 <= Node.val <= 10^4`

## Examples

### Example 1

```text
Input: p = [1,2,3], q = [1,2,3]
Output: true
```

### Example 2

```text
Input: p = [1,2], q = [1,null,2]
Output: false
```

### Example 3

```text
Input: p = [1,2,1], q = [1,1,2]
Output: false
```

## Approach

### Method 1: Recursive (DFS)

1. **Base Cases**:
   - If both nodes are null, return true
   - If one is null and other is not, return false
   - If values are different, return false
2. **Recursive Case**: Check left and right subtrees
3. **Time Complexity**: O(min(m,n)) where m,n are number of nodes
4. **Space Complexity**: O(min(m,n)) for recursion stack

### Method 2: Iterative (Stack/Queue)

1. **Stack-based traversal** of both trees simultaneously
2. **Compare nodes** at each step
3. **Time Complexity**: O(min(m,n))
4. **Space Complexity**: O(min(m,n))

### Algorithm Steps (Recursive)

1. Check if both nodes are null (same)
2. Check if one is null and other is not (different)
3. Check if values are different (different)
4. Recursively check left and right subtrees
5. Return true only if both subtrees are identical

## Time Complexity

- O(min(m,n)) where m and n are the number of nodes in the trees

## Space Complexity

- Recursive: O(min(m,n)) for the recursion stack
- Iterative: O(min(m,n)) for the stack/queue