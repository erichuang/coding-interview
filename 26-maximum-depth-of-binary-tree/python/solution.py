from typing import Optional
from collections import deque


class TreeNode:
    """Definition for a binary tree node."""
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left: Optional['TreeNode'] = left
        self.right: Optional['TreeNode'] = right


def max_depth_recursive(root: Optional[TreeNode]) -> int:
    """
    Calculate maximum depth using recursion (DFS).

    Args:
        root: Root of the binary tree

    Returns:
        Maximum depth of the tree

    Time Complexity: O(n)
    Space Complexity: O(h) where h is height of tree
    """
    if not root:
        return 0

    left_depth = max_depth_recursive(root.left)
    right_depth = max_depth_recursive(root.right)

    return 1 + max(left_depth, right_depth)


def max_depth_bfs(root: Optional[TreeNode]) -> int:
    """
    Calculate maximum depth using BFS (level-order traversal).

    Time Complexity: O(n)
    Space Complexity: O(w) where w is maximum width
    """
    if not root:
        return 0

    queue = deque([root])
    depth = 0

    while queue:
        depth += 1
        level_size = len(queue)

        # Process all nodes at current level
        for _ in range(level_size):
            node = queue.popleft()

            if node.left:
                queue.append(node.left)
            if node.right:
                queue.append(node.right)

    return depth


def max_depth_dfs_iterative(root: Optional[TreeNode]) -> int:
    """
    Calculate maximum depth using iterative DFS with stack.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not root:
        return 0

    stack = [(root, 1)]  # (node, depth)
    max_depth = 0

    while stack:
        node, depth = stack.pop()
        max_depth = max(max_depth, depth)

        if node.right:
            stack.append((node.right, depth + 1))
        if node.left:
            stack.append((node.left, depth + 1))

    return max_depth


def create_tree_from_list(vals):
    """Helper function to create binary tree from level-order list."""
    if not vals or vals[0] is None:
        return None

    root = TreeNode(vals[0])
    queue = deque([root])
    i = 1

    while queue and i < len(vals):
        node = queue.popleft()

        # Add left child
        if i < len(vals) and vals[i] is not None:
            node.left = TreeNode(vals[i])
            queue.append(node.left)
        i += 1

        # Add right child
        if i < len(vals) and vals[i] is not None:
            node.right = TreeNode(vals[i])
            queue.append(node.right)
        i += 1

    return root


def test_max_depth():
    """Test cases for max_depth functions."""

    # Test case 1: [3,9,20,null,null,15,7]
    root1 = create_tree_from_list([3, 9, 20, None, None, 15, 7])
    expected1 = 3
    assert max_depth_recursive(root1) == expected1
    assert max_depth_bfs(root1) == expected1
    assert max_depth_dfs_iterative(root1) == expected1

    # Test case 2: [1,null,2]
    root2 = create_tree_from_list([1, None, 2])
    expected2 = 2
    assert max_depth_recursive(root2) == expected2
    assert max_depth_bfs(root2) == expected2
    assert max_depth_dfs_iterative(root2) == expected2

    # Test case 3: Empty tree
    root3 = None
    expected3 = 0
    assert max_depth_recursive(root3) == expected3
    assert max_depth_bfs(root3) == expected3
    assert max_depth_dfs_iterative(root3) == expected3

    # Test case 4: Single node
    root4 = create_tree_from_list([1])
    expected4 = 1
    assert max_depth_recursive(root4) == expected4
    assert max_depth_bfs(root4) == expected4
    assert max_depth_dfs_iterative(root4) == expected4

    # Test case 5: Complete binary tree
    root5 = create_tree_from_list([1, 2, 3, 4, 5, 6, 7])
    expected5 = 3
    assert max_depth_recursive(root5) == expected5
    assert max_depth_bfs(root5) == expected5
    assert max_depth_dfs_iterative(root5) == expected5

    # Test case 6: Left skewed tree
    root6 = create_tree_from_list([1, 2, None, 3, None, None, None])
    expected6 = 3
    assert max_depth_recursive(root6) == expected6
    assert max_depth_bfs(root6) == expected6
    assert max_depth_dfs_iterative(root6) == expected6

    print("All test cases passed!")


if __name__ == "__main__":
    test_max_depth()