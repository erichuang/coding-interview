from typing import List, Optional


class TreeNode:
    """Definition for a binary tree node."""
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left: Optional['TreeNode'] = left
        self.right: Optional['TreeNode'] = right


def inorder_traversal_recursive(root: Optional[TreeNode]) -> List[int]:
    """
    Inorder traversal using recursion.

    Args:
        root: Root of the binary tree

    Returns:
        List of node values in inorder sequence

    Time Complexity: O(n)
    Space Complexity: O(h) where h is height of tree
    """
    result = []

    def inorder(node):
        if node:
            inorder(node.left)   # Traverse left subtree
            result.append(node.val)  # Process current node
            inorder(node.right)  # Traverse right subtree

    inorder(root)
    return result


def inorder_traversal_iterative(root: Optional[TreeNode]) -> List[int]:
    """
    Inorder traversal using iterative approach with stack.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    result = []
    stack = []
    current = root

    while stack or current:
        # Go to the leftmost node
        while current:
            stack.append(current)
            current = current.left

        # Current must be None at this point
        current = stack.pop()
        result.append(current.val)

        # Move to right subtree
        current = current.right

    return result


def inorder_traversal_morris(root: Optional[TreeNode]) -> List[int]:
    """
    Inorder traversal using Morris traversal (O(1) space).

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    result = []
    current = root

    while current:
        if not current.left:
            # No left subtree, process current and go right
            result.append(current.val)
            current = current.right
        else:
            # Find inorder predecessor
            predecessor = current.left
            while predecessor.right and predecessor.right != current:
                predecessor = predecessor.right

            if not predecessor.right:
                # Make current the right child of predecessor
                predecessor.right = current
                current = current.left
            else:
                # Revert the changes made
                predecessor.right = None
                result.append(current.val)
                current = current.right

    return result


def create_tree_from_list(vals):
    """Helper function to create binary tree from level-order list."""
    if not vals:
        return None

    root = TreeNode(vals[0])
    queue = [root]
    i = 1

    while queue and i < len(vals):
        node = queue.pop(0)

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


def test_inorder_traversal():
    """Test cases for inorder traversal functions."""

    # Test case 1: [1,null,2,3]
    root1 = create_tree_from_list([1, None, 2, 3])
    expected1 = [1, 3, 2]
    assert inorder_traversal_recursive(root1) == expected1
    assert inorder_traversal_iterative(root1) == expected1
    assert inorder_traversal_morris(root1) == expected1

    # Test case 2: Empty tree
    root2 = None
    expected2 = []
    assert inorder_traversal_recursive(root2) == expected2
    assert inorder_traversal_iterative(root2) == expected2
    assert inorder_traversal_morris(root2) == expected2

    # Test case 3: Single node
    root3 = create_tree_from_list([1])
    expected3 = [1]
    assert inorder_traversal_recursive(root3) == expected3
    assert inorder_traversal_iterative(root3) == expected3
    assert inorder_traversal_morris(root3) == expected3

    # Test case 4: Complete binary tree
    root4 = create_tree_from_list([1, 2, 3, 4, 5, 6, 7])
    expected4 = [4, 2, 5, 1, 6, 3, 7]
    assert inorder_traversal_recursive(root4) == expected4
    assert inorder_traversal_iterative(root4) == expected4
    assert inorder_traversal_morris(root4) == expected4

    # Test case 5: Left skewed tree
    root5 = create_tree_from_list([1, 2, None, 3, None, None, None])
    expected5 = [3, 2, 1]
    assert inorder_traversal_recursive(root5) == expected5
    assert inorder_traversal_iterative(root5) == expected5
    assert inorder_traversal_morris(root5) == expected5

    print("All test cases passed!")


if __name__ == "__main__":
    test_inorder_traversal()