from typing import Optional
from collections import deque


# Definition for a binary tree node
class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def has_path_sum_recursive(root: Optional[TreeNode], target_sum: int) -> bool:
    """
    Check if tree has root-to-leaf path with target sum using recursion.

    Args:
        root: Root node of the binary tree
        target_sum: Target sum for root-to-leaf path

    Returns:
        True if such path exists, False otherwise

    Time Complexity: O(n) where n is the number of nodes
    Space Complexity: O(h) where h is the height of the tree
    """
    # Base case: empty tree
    if not root:
        return False

    # Check if it's a leaf node
    if not root.left and not root.right:
        return root.val == target_sum

    # Recursively check left and right subtrees with updated sum
    remaining_sum = target_sum - root.val
    return (has_path_sum_recursive(root.left, remaining_sum) or
            has_path_sum_recursive(root.right, remaining_sum))


def has_path_sum_iterative_dfs(root: Optional[TreeNode], target_sum: int) -> bool:
    """
    Check if tree has root-to-leaf path with target sum using iterative DFS.

    Args:
        root: Root node of the binary tree
        target_sum: Target sum for root-to-leaf path

    Returns:
        True if such path exists, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(n) for stack
    """
    if not root:
        return False

    # Stack stores (node, remaining_sum) tuples
    stack = [(root, target_sum - root.val)]

    while stack:
        node, remaining = stack.pop()

        # Check if it's a leaf node
        if not node.left and not node.right:
            if remaining == 0:
                return True

        # Add children to stack
        if node.right:
            stack.append((node.right, remaining - node.right.val))
        if node.left:
            stack.append((node.left, remaining - node.left.val))

    return False


def has_path_sum_bfs(root: Optional[TreeNode], target_sum: int) -> bool:
    """
    Check if tree has root-to-leaf path with target sum using BFS.

    Args:
        root: Root node of the binary tree
        target_sum: Target sum for root-to-leaf path

    Returns:
        True if such path exists, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(w) where w is the maximum width of the tree
    """
    if not root:
        return False

    # Queue stores (node, remaining_sum) tuples
    queue = deque([(root, target_sum - root.val)])

    while queue:
        node, remaining = queue.popleft()

        # Check if it's a leaf node
        if not node.left and not node.right:
            if remaining == 0:
                return True

        # Add children to queue
        if node.left:
            queue.append((node.left, remaining - node.left.val))
        if node.right:
            queue.append((node.right, remaining - node.right.val))

    return False


def has_path_sum_with_path(root: Optional[TreeNode], target_sum: int) -> tuple[bool, list[int]]:
    """
    Check if tree has root-to-leaf path with target sum and return the path.

    Args:
        root: Root node of the binary tree
        target_sum: Target sum for root-to-leaf path

    Returns:
        Tuple of (has_path, path) where path is list of node values

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not root:
        return False, []

    def dfs(node: Optional[TreeNode], remaining: int, path: list[int]) -> tuple[bool, list[int]]:
        if not node:
            return False, []

        # Add current node to path
        current_path = path + [node.val]

        # Check if it's a leaf node
        if not node.left and not node.right:
            if node.val == remaining:
                return True, current_path
            else:
                return False, []

        # Check left subtree
        found, result_path = dfs(node.left, remaining - node.val, current_path)
        if found:
            return True, result_path

        # Check right subtree
        found, result_path = dfs(node.right, remaining - node.val, current_path)
        if found:
            return True, result_path

        return False, []

    return dfs(root, target_sum, [])


# Test cases
def test_has_path_sum():
    """Test the path sum functions."""

    # Test case 1: Standard case with path
    # Tree: [5,4,8,11,null,13,4,7,2,null,null,null,1]
    root1 = TreeNode(5)
    root1.left = TreeNode(4)
    root1.right = TreeNode(8)
    root1.left.left = TreeNode(11)
    root1.left.left.left = TreeNode(7)
    root1.left.left.right = TreeNode(2)
    root1.right.left = TreeNode(13)
    root1.right.right = TreeNode(4)
    root1.right.right.right = TreeNode(1)

    # Test case 2: No valid path
    root2 = TreeNode(1)
    root2.left = TreeNode(2)
    root2.right = TreeNode(3)

    # Test case 3: Empty tree
    root3 = None

    # Test case 4: Single node matching target
    root4 = TreeNode(5)

    # Test case 5: Single node not matching target
    root5 = TreeNode(3)

    # Test case 6: Negative values
    root6 = TreeNode(-3)
    root6.left = TreeNode(9)
    root6.right = TreeNode(-6)
    root6.left.left = TreeNode(4)
    root6.left.right = TreeNode(2)

    test_cases = [
        (root1, 22, True, "Standard case with valid path"),
        (root1, 26, True, "Alternative path (5->8->13)"),
        (root2, 5, False, "No valid path"),
        (root3, 0, False, "Empty tree"),
        (root4, 5, True, "Single node matching"),
        (root5, 5, False, "Single node not matching"),
        (root6, 10, True, "Negative values (-3->9->4)"),
    ]

    functions = [
        ("Recursive", has_path_sum_recursive),
        ("Iterative DFS", has_path_sum_iterative_dfs),
        ("BFS", has_path_sum_bfs)
    ]

    for i, (root, target, expected, description) in enumerate(test_cases):
        print(f"Test case {i + 1}: {description}")
        print(f"  Target sum: {target}, Expected: {expected}")

        for name, func in functions:
            result = func(root, target)
            status = "PASSED" if result == expected else "FAILED"
            print(f"  {name}: {result} [{status}]")

        # Test path finding function for valid cases
        if expected:
            found, path = has_path_sum_with_path(root, target)
            if found:
                print(f"  Found path: {path} (sum: {sum(path)})")
            else:
                print(f"  Path finding failed!")

        print()

    print("All path sum tests completed!")


if __name__ == "__main__":
    test_has_path_sum()