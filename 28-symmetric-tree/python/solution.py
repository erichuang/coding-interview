from typing import Optional
from collections import deque


class TreeNode:
    """Definition for a binary tree node."""
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left: Optional['TreeNode'] = left
        self.right: Optional['TreeNode'] = right


def is_symmetric_recursive(root: Optional[TreeNode]) -> bool:
    """
    Check if binary tree is symmetric using recursion.

    Args:
        root: Root of the binary tree

    Returns:
        True if tree is symmetric, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(h) where h is height of tree
    """
    if not root:
        return True

    def is_mirror(left: Optional[TreeNode], right: Optional[TreeNode]) -> bool:
        """Helper function to check if two subtrees are mirrors."""
        # Both are None
        if not left and not right:
            return True

        # One is None, the other is not
        if not left or not right:
            return False

        # Values are different
        if left.val != right.val:
            return False

        # Check if left.left mirrors right.right AND left.right mirrors right.left
        return (is_mirror(left.left, right.right) and
                is_mirror(left.right, right.left))

    return is_mirror(root.left, root.right)


def is_symmetric_iterative(root: Optional[TreeNode]) -> bool:
    """
    Check if binary tree is symmetric using iterative approach with queue.

    Time Complexity: O(n)
    Space Complexity: O(w) where w is maximum width
    """
    if not root:
        return True

    queue: deque = deque([(root.left, root.right)])

    while queue:
        left, right = queue.popleft()

        # Both are None
        if not left and not right:
            continue

        # One is None, the other is not
        if not left or not right:
            return False

        # Values are different
        if left.val != right.val:
            return False

        # Add children in mirror order
        queue.append((left.left, right.right))
        queue.append((left.right, right.left))

    return True


def is_symmetric_stack(root: Optional[TreeNode]) -> bool:
    """
    Check if binary tree is symmetric using stack-based approach.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not root:
        return True

    stack: list = [(root.left, root.right)]

    while stack:
        left, right = stack.pop()

        # Both are None
        if not left and not right:
            continue

        # One is None, the other is not
        if not left or not right:
            return False

        # Values are different
        if left.val != right.val:
            return False

        # Add children in mirror order
        stack.append((left.left, right.right))
        stack.append((left.right, right.left))

    return True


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


def test_is_symmetric():
    """Test cases for is_symmetric functions."""

    # Test case 1: Symmetric tree [1,2,2,3,4,4,3]
    root1 = create_tree_from_list([1, 2, 2, 3, 4, 4, 3])
    assert is_symmetric_recursive(root1) == True
    assert is_symmetric_iterative(root1) == True
    assert is_symmetric_stack(root1) == True

    # Test case 2: Asymmetric tree [1,2,2,null,3,null,3]
    root2 = create_tree_from_list([1, 2, 2, None, 3, None, 3])
    assert is_symmetric_recursive(root2) == False
    assert is_symmetric_iterative(root2) == False
    assert is_symmetric_stack(root2) == False

    # Test case 3: Single node (symmetric)
    root3 = create_tree_from_list([1])
    assert is_symmetric_recursive(root3) == True
    assert is_symmetric_iterative(root3) == True
    assert is_symmetric_stack(root3) == True

    # Test case 4: Empty tree (symmetric)
    root4 = None
    assert is_symmetric_recursive(root4) == True
    assert is_symmetric_iterative(root4) == True
    assert is_symmetric_stack(root4) == True

    # Test case 5: Two level symmetric tree [1,2,2]
    root5 = create_tree_from_list([1, 2, 2])
    assert is_symmetric_recursive(root5) == True
    assert is_symmetric_iterative(root5) == True
    assert is_symmetric_stack(root5) == True

    # Test case 6: Two level asymmetric tree [1,2,3]
    root6 = create_tree_from_list([1, 2, 3])
    assert is_symmetric_recursive(root6) == False
    assert is_symmetric_iterative(root6) == False
    assert is_symmetric_stack(root6) == False

    print("All test cases passed!")


if __name__ == "__main__":
    test_is_symmetric()