from typing import Optional


# Definition for a binary tree node
class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def is_valid_bst_bounds(root: Optional[TreeNode]) -> bool:
    """
    Validate BST using recursive approach with min/max bounds.

    Args:
        root: Root node of the binary tree

    Returns:
        True if the tree is a valid BST, False otherwise

    Time Complexity: O(n) where n is the number of nodes
    Space Complexity: O(h) where h is the height of the tree (recursion stack)
    """

    def validate(node: Optional[TreeNode], min_val: float, max_val: float) -> bool:
        # Empty tree is valid BST
        if not node:
            return True

        # Check if current node violates BST property
        if node.val <= min_val or node.val >= max_val:
            return False

        # Recursively validate left and right subtrees with updated bounds
        return (validate(node.left, min_val, node.val) and
                validate(node.right, node.val, max_val))

    return validate(root, float('-inf'), float('inf'))


def is_valid_bst_inorder(root: Optional[TreeNode]) -> bool:
    """
    Validate BST using inorder traversal approach.

    Args:
        root: Root node of the binary tree

    Returns:
        True if the tree is a valid BST, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(n) for recursion stack
    """

    def inorder(node: Optional[TreeNode], values: list) -> None:
        if node:
            inorder(node.left, values)
            values.append(node.val)
            inorder(node.right, values)

    values = []
    inorder(root, values)

    # Check if values are in strictly increasing order
    for i in range(1, len(values)):
        if values[i] <= values[i - 1]:
            return False

    return True


def is_valid_bst_inorder_optimized(root: Optional[TreeNode]) -> bool:
    """
    Validate BST using optimized inorder traversal (early termination).

    Args:
        root: Root node of the binary tree

    Returns:
        True if the tree is a valid BST, False otherwise

    Time Complexity: O(n) - best case can terminate early
    Space Complexity: O(n) for recursion stack
    """

    prev_val = [float('-inf')]  # Use list to maintain reference

    def inorder(node: Optional[TreeNode]) -> bool:
        if not node:
            return True

        # Check left subtree
        if not inorder(node.left):
            return False

        # Check current node
        if node.val <= prev_val[0]:
            return False
        prev_val[0] = node.val

        # Check right subtree
        return inorder(node.right)

    return inorder(root)


def is_valid_bst_iterative(root: Optional[TreeNode]) -> bool:
    """
    Validate BST using iterative inorder traversal with stack.

    Args:
        root: Root node of the binary tree

    Returns:
        True if the tree is a valid BST, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(n) for stack
    """

    stack = []
    prev_val = float('-inf')
    current = root

    while stack or current:
        # Go to leftmost node
        while current:
            stack.append(current)
            current = current.left

        # Process current node
        current = stack.pop()
        if current.val <= prev_val:
            return False
        prev_val = current.val

        # Move to right subtree
        current = current.right

    return True


# Test cases
def test_is_valid_bst():
    """Test the BST validation functions."""

    # Test case 1: Valid BST [2,1,3]
    root1 = TreeNode(2)
    root1.left = TreeNode(1)
    root1.right = TreeNode(3)

    # Test case 2: Invalid BST [5,1,4,null,null,3,6]
    root2 = TreeNode(5)
    root2.left = TreeNode(1)
    root2.right = TreeNode(4)
    root2.right.left = TreeNode(3)
    root2.right.right = TreeNode(6)

    # Test case 3: Invalid BST [2,2,2]
    root3 = TreeNode(2)
    root3.left = TreeNode(2)
    root3.right = TreeNode(2)

    # Test case 4: Single node
    root4 = TreeNode(1)

    # Test case 5: Empty tree
    root5 = None

    test_cases = [
        (root1, True),   # Valid BST
        (root2, False),  # Invalid BST
        (root3, False),  # Invalid BST (duplicates)
        (root4, True),   # Single node
        (root5, True),   # Empty tree
    ]

    functions = [
        is_valid_bst_bounds,
        is_valid_bst_inorder,
        is_valid_bst_inorder_optimized,
        is_valid_bst_iterative
    ]

    for i, (root, expected) in enumerate(test_cases):
        for func in functions:
            result = func(root)
            if result != expected:
                print(f"Test case {i + 1} failed for {func.__name__}: "
                      f"expected {expected}, got {result}")
                return

    print("All test cases passed!")


if __name__ == "__main__":
    test_is_valid_bst()