from typing import Optional, List
from collections import deque


# Definition for a binary tree node
class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def right_side_view_bfs(root: Optional[TreeNode]) -> List[int]:
    """
    Get right side view using BFS level order traversal.

    Args:
        root: Root node of the binary tree

    Returns:
        List of rightmost node values at each level

    Time Complexity: O(n) where n is the number of nodes
    Space Complexity: O(w) where w is the maximum width of the tree
    """
    if not root:
        return []

    result = []
    queue = deque([root])

    while queue:
        level_size = len(queue)
        rightmost_val = None

        # Process all nodes at current level
        for i in range(level_size):
            node = queue.popleft()
            rightmost_val = node.val  # Last node processed is rightmost

            # Add children for next level
            if node.left:
                queue.append(node.left)
            if node.right:
                queue.append(node.right)

        result.append(rightmost_val)

    return result


def right_side_view_dfs(root: Optional[TreeNode]) -> List[int]:
    """
    Get right side view using DFS with reverse preorder traversal.

    Args:
        root: Root node of the binary tree

    Returns:
        List of rightmost node values at each level

    Time Complexity: O(n)
    Space Complexity: O(h) where h is the height of the tree
    """
    if not root:
        return []

    result = []

    def dfs(node: Optional[TreeNode], level: int) -> None:
        if not node:
            return

        # If this is the first node we see at this level, it's the rightmost
        if level == len(result):
            result.append(node.val)

        # Visit right first, then left (reverse preorder)
        dfs(node.right, level + 1)
        dfs(node.left, level + 1)

    dfs(root, 0)
    return result


def right_side_view_level_tracking(root: Optional[TreeNode]) -> List[int]:
    """
    Get right side view using BFS with explicit level tracking.

    Args:
        root: Root node of the binary tree

    Returns:
        List of rightmost node values at each level

    Time Complexity: O(n)
    Space Complexity: O(w)
    """
    if not root:
        return []

    result = []
    queue = deque([(root, 0)])  # (node, level)
    level_rightmost = {}  # level -> rightmost value

    while queue:
        node, level = queue.popleft()

        # Update rightmost value for this level
        level_rightmost[level] = node.val

        # Add children with next level
        if node.left:
            queue.append((node.left, level + 1))
        if node.right:
            queue.append((node.right, level + 1))

    # Convert dictionary to list
    max_level = max(level_rightmost.keys())
    for level in range(max_level + 1):
        result.append(level_rightmost[level])

    return result


def right_side_view_iterative_dfs(root: Optional[TreeNode]) -> List[int]:
    """
    Get right side view using iterative DFS with stack.

    Args:
        root: Root node of the binary tree

    Returns:
        List of rightmost node values at each level

    Time Complexity: O(n)
    Space Complexity: O(h)
    """
    if not root:
        return []

    result = []
    stack = [(root, 0)]  # (node, level)

    while stack:
        node, level = stack.pop()

        # If this is the first node we see at this level, it's the rightmost
        if level == len(result):
            result.append(node.val)

        # Add left first, then right (so right is processed first due to stack LIFO)
        if node.left:
            stack.append((node.left, level + 1))
        if node.right:
            stack.append((node.right, level + 1))

    return result


def right_side_view_with_coordinates(root: Optional[TreeNode]) -> List[tuple[int, int, int]]:
    """
    Get right side view with additional coordinate information.

    Args:
        root: Root node of the binary tree

    Returns:
        List of tuples (value, level, horizontal_position) for rightmost nodes

    Time Complexity: O(n)
    Space Complexity: O(w)
    """
    if not root:
        return []

    level_rightmost = {}  # level -> (value, horizontal_position)
    queue = deque([(root, 0, 0)])  # (node, level, horizontal_position)

    while queue:
        node, level, h_pos = queue.popleft()

        # Update rightmost for this level if this position is more to the right
        if level not in level_rightmost or h_pos > level_rightmost[level][1]:
            level_rightmost[level] = (node.val, h_pos)

        # Add children
        if node.left:
            queue.append((node.left, level + 1, h_pos * 2))
        if node.right:
            queue.append((node.right, level + 1, h_pos * 2 + 1))

    # Convert to result format
    result = []
    for level in sorted(level_rightmost.keys()):
        value, h_pos = level_rightmost[level]
        result.append((value, level, h_pos))

    return result


# Test cases
def test_right_side_view():
    """Test the right side view functions."""

    # Test case 1: Standard case [1,2,3,null,5,null,4]
    root1 = TreeNode(1)
    root1.left = TreeNode(2)
    root1.right = TreeNode(3)
    root1.left.right = TreeNode(5)
    root1.right.right = TreeNode(4)
    expected1 = [1, 3, 4]

    # Test case 2: Right skewed [1,null,3]
    root2 = TreeNode(1)
    root2.right = TreeNode(3)
    expected2 = [1, 3]

    # Test case 3: Empty tree
    root3 = None
    expected3 = []

    # Test case 4: Single node
    root4 = TreeNode(1)
    expected4 = [1]

    # Test case 5: Left skewed tree
    root5 = TreeNode(1)
    root5.left = TreeNode(2)
    root5.left.left = TreeNode(3)
    expected5 = [1, 2, 3]

    # Test case 6: Complete binary tree
    root6 = TreeNode(1)
    root6.left = TreeNode(2)
    root6.right = TreeNode(3)
    root6.left.left = TreeNode(4)
    root6.left.right = TreeNode(5)
    root6.right.left = TreeNode(6)
    root6.right.right = TreeNode(7)
    expected6 = [1, 3, 7]

    # Test case 7: Complex tree with left deeper than right
    root7 = TreeNode(1)
    root7.left = TreeNode(2)
    root7.right = TreeNode(3)
    root7.left.left = TreeNode(4)
    root7.left.left.right = TreeNode(5)
    expected7 = [1, 3, 4, 5]

    test_cases = [
        (root1, expected1, "Standard case"),
        (root2, expected2, "Right skewed"),
        (root3, expected3, "Empty tree"),
        (root4, expected4, "Single node"),
        (root5, expected5, "Left skewed"),
        (root6, expected6, "Complete tree"),
        (root7, expected7, "Left deeper than right")
    ]

    functions = [
        ("BFS", right_side_view_bfs),
        ("DFS", right_side_view_dfs),
        ("Level Tracking", right_side_view_level_tracking),
        ("Iterative DFS", right_side_view_iterative_dfs)
    ]

    for i, (root, expected, description) in enumerate(test_cases):
        print(f"Test case {i + 1}: {description}")
        print(f"  Expected: {expected}")

        for name, func in functions:
            result = func(root)
            status = "PASSED" if result == expected else "FAILED"
            print(f"  {name}: {result} [{status}]")

        # Test coordinate function for non-empty trees
        if root:
            coords = right_side_view_with_coordinates(root)
            coord_values = [coord[0] for coord in coords]
            coord_status = "PASSED" if coord_values == expected else "FAILED"
            print(f"  With Coordinates: {coords} -> {coord_values} [{coord_status}]")

        print()

    print("All right side view tests completed!")


if __name__ == "__main__":
    test_right_side_view()