# Symmetric Tree

## Problem Description

Given the root of a binary tree, check whether it is a mirror of itself (i.e., symmetric around its center).

## Constraints

- The number of nodes in the tree is in the range `[1, 1000]`
- `-100 <= Node.val <= 100`

## Examples

### Example 1

```text
Input: root = [1,2,2,3,4,4,3]
Output: true
```

### Example 2

```text
Input: root = [1,2,2,null,3,null,3]
Output: false
```

## Approach

### Method 1: Recursive

1. **Helper function**: Check if two subtrees are mirrors of each other
2. **Base cases**:
   - Both null → true
   - One null, one not → false
   - Different values → false
3. **Recursive case**: Check if left.left mirrors right.right AND left.right mirrors right.left
4. **Time Complexity**: O(n)
5. **Space Complexity**: O(h) where h is height of tree

### Method 2: Iterative (Queue/Stack)

1. **Two queues/stacks**: One for left subtree, one for right subtree
2. **Compare nodes** level by level in mirror order
3. **Time Complexity**: O(n)
4. **Space Complexity**: O(w) where w is maximum width

### Algorithm Steps (Recursive)

1. Handle edge case: empty tree is symmetric
2. Call helper function with left and right subtrees
3. In helper function:
   - Check base cases (both null, one null, different values)
   - Recursively check if left.left mirrors right.right
   - Recursively check if left.right mirrors right.left
4. Return true only if both recursive calls return true

## Time Complexity

- O(n) where n is the number of nodes in the tree

## Space Complexity

- Recursive: O(h) where h is the height of the tree
- Iterative: O(w) where w is the maximum width of the tree
