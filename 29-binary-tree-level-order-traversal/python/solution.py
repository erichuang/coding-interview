from typing import Optional, List
from collections import deque


# Definition for a binary tree node
class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def level_order_bfs(root: Optional[TreeNode]) -> List[List[int]]:
    """
    Level order traversal using BFS with queue.

    Args:
        root: Root node of the binary tree

    Returns:
        List of lists containing values at each level

    Time Complexity: O(n) where n is the number of nodes
    Space Complexity: O(w) where w is the maximum width of the tree
    """
    if not root:
        return []

    result = []
    queue = deque([root])

    while queue:
        level_size = len(queue)
        level_values = []

        # Process all nodes at current level
        for _ in range(level_size):
            node = queue.popleft()
            level_values.append(node.val)

            # Add children for next level
            if node.left:
                queue.append(node.left)
            if node.right:
                queue.append(node.right)

        result.append(level_values)

    return result


def level_order_dfs(root: Optional[TreeNode]) -> List[List[int]]:
    """
    Level order traversal using DFS with level tracking.

    Args:
        root: Root node of the binary tree

    Returns:
        List of lists containing values at each level

    Time Complexity: O(n)
    Space Complexity: O(h) where h is the height of the tree
    """
    if not root:
        return []

    result = []

    def dfs(node: Optional[TreeNode], level: int) -> None:
        if not node:
            return

        # Add new level if this is the first node at this level
        if level >= len(result):
            result.append([])

        # Add current node to its level
        result[level].append(node.val)

        # Traverse children
        dfs(node.left, level + 1)
        dfs(node.right, level + 1)

    dfs(root, 0)
    return result


def level_order_two_queues(root: Optional[TreeNode]) -> List[List[int]]:
    """
    Level order traversal using two queues approach.

    Args:
        root: Root node of the binary tree

    Returns:
        List of lists containing values at each level

    Time Complexity: O(n)
    Space Complexity: O(w) where w is the maximum width of the tree
    """
    if not root:
        return []

    result = []
    current_level = deque([root])

    while current_level:
        next_level = deque()
        level_values = []

        while current_level:
            node = current_level.popleft()
            level_values.append(node.val)

            if node.left:
                next_level.append(node.left)
            if node.right:
                next_level.append(node.right)

        result.append(level_values)
        current_level = next_level

    return result


def level_order_iterative_levels(root: Optional[TreeNode]) -> List[List[int]]:
    """
    Level order traversal using iterative approach with explicit level tracking.

    Args:
        root: Root node of the binary tree

    Returns:
        List of lists containing values at each level

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not root:
        return []

    result = []
    queue = deque([(root, 0)])  # (node, level)

    while queue:
        node, level = queue.popleft()

        # Add new level if needed
        if level >= len(result):
            result.append([])

        result[level].append(node.val)

        # Add children with next level
        if node.left:
            queue.append((node.left, level + 1))
        if node.right:
            queue.append((node.right, level + 1))

    return result


# Test cases
def test_level_order():
    """Test the level order traversal functions."""

    # Test case 1: [3,9,20,null,null,15,7]
    root1 = TreeNode(3)
    root1.left = TreeNode(9)
    root1.right = TreeNode(20)
    root1.right.left = TreeNode(15)
    root1.right.right = TreeNode(7)
    expected1 = [[3], [9, 20], [15, 7]]

    # Test case 2: Single node
    root2 = TreeNode(1)
    expected2 = [[1]]

    # Test case 3: Empty tree
    root3 = None
    expected3 = []

    # Test case 4: Left skewed tree
    root4 = TreeNode(1)
    root4.left = TreeNode(2)
    root4.left.left = TreeNode(3)
    expected4 = [[1], [2], [3]]

    # Test case 5: Right skewed tree
    root5 = TreeNode(1)
    root5.right = TreeNode(2)
    root5.right.right = TreeNode(3)
    expected5 = [[1], [2], [3]]

    # Test case 6: Complete binary tree
    root6 = TreeNode(1)
    root6.left = TreeNode(2)
    root6.right = TreeNode(3)
    root6.left.left = TreeNode(4)
    root6.left.right = TreeNode(5)
    root6.right.left = TreeNode(6)
    root6.right.right = TreeNode(7)
    expected6 = [[1], [2, 3], [4, 5, 6, 7]]

    test_cases = [
        (root1, expected1, "Standard case"),
        (root2, expected2, "Single node"),
        (root3, expected3, "Empty tree"),
        (root4, expected4, "Left skewed"),
        (root5, expected5, "Right skewed"),
        (root6, expected6, "Complete tree")
    ]

    functions = [
        ("BFS", level_order_bfs),
        ("DFS", level_order_dfs),
        ("Two queues", level_order_two_queues),
        ("Iterative levels", level_order_iterative_levels)
    ]

    for i, (root, expected, description) in enumerate(test_cases):
        print(f"Test case {i + 1}: {description}")
        for name, func in functions:
            result = func(root)
            if result != expected:
                print(f"  {name} FAILED: expected {expected}, got {result}")
                return
            else:
                print(f"  {name}: PASSED")
        print()

    print("All test cases passed!")


if __name__ == "__main__":
    test_level_order()