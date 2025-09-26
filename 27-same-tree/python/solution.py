from typing import Optional
from collections import deque


class TreeNode:
    """Definition for a binary tree node."""
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left: Optional['TreeNode'] = left
        self.right: Optional['TreeNode'] = right


def is_same_tree_recursive(p: Optional[TreeNode], q: Optional[TreeNode]) -> bool:
    """
    Check if two binary trees are identical using recursion.

    Args:
        p: Root of first binary tree
        q: Root of second binary tree

    Returns:
        True if trees are identical, False otherwise

    Time Complexity: O(min(m,n))
    Space Complexity: O(min(m,n))
    """
    # Base case: both nodes are None
    if not p and not q:
        return True

    # One is None, the other is not
    if not p or not q:
        return False

    # Values are different
    if p.val != q.val:
        return False

    # Recursively check left and right subtrees
    return (is_same_tree_recursive(p.left, q.left) and
            is_same_tree_recursive(p.right, q.right))


def is_same_tree_iterative(p: Optional[TreeNode], q: Optional[TreeNode]) -> bool:
    """
    Check if two binary trees are identical using iterative approach.

    Time Complexity: O(min(m,n))
    Space Complexity: O(min(m,n))
    """
    if not p and not q:
        return True

    if not p or not q:
        return False

    # Use deque for BFS traversal
    queue: deque = deque([(p, q)])

    while queue:
        node1, node2 = queue.popleft()

        # Both are None
        if not node1 and not node2:
            continue

        # One is None, the other is not
        if not node1 or not node2:
            return False

        # Values are different
        if node1.val != node2.val:
            return False

        # Add children to queue
        queue.append((node1.left, node2.left))
        queue.append((node1.right, node2.right))

    return True


def is_same_tree_stack(p: Optional[TreeNode], q: Optional[TreeNode]) -> bool:
    """
    Check if two binary trees are identical using stack-based DFS.

    Time Complexity: O(min(m,n))
    Space Complexity: O(min(m,n))
    """
    if not p and not q:
        return True

    if not p or not q:
        return False

    stack: list = [(p, q)]

    while stack:
        node1, node2 = stack.pop()

        # Both are None
        if not node1 and not node2:
            continue

        # One is None, the other is not
        if not node1 or not node2:
            return False

        # Values are different
        if node1.val != node2.val:
            return False

        # Add children to stack
        stack.append((node1.right, node2.right))
        stack.append((node1.left, node2.left))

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


def test_is_same_tree():
    """Test cases for is_same_tree functions."""

    # Test case 1: Same trees [1,2,3]
    p1 = create_tree_from_list([1, 2, 3])
    q1 = create_tree_from_list([1, 2, 3])
    assert is_same_tree_recursive(p1, q1) == True
    assert is_same_tree_iterative(p1, q1) == True
    assert is_same_tree_stack(p1, q1) == True

    # Test case 2: Different structure [1,2] vs [1,null,2]
    p2 = create_tree_from_list([1, 2])
    q2 = create_tree_from_list([1, None, 2])
    assert is_same_tree_recursive(p2, q2) == False
    assert is_same_tree_iterative(p2, q2) == False
    assert is_same_tree_stack(p2, q2) == False

    # Test case 3: Different values [1,2,1] vs [1,1,2]
    p3 = create_tree_from_list([1, 2, 1])
    q3 = create_tree_from_list([1, 1, 2])
    assert is_same_tree_recursive(p3, q3) == False
    assert is_same_tree_iterative(p3, q3) == False
    assert is_same_tree_stack(p3, q3) == False

    # Test case 4: Both empty trees
    p4 = None
    q4 = None
    assert is_same_tree_recursive(p4, q4) == True
    assert is_same_tree_iterative(p4, q4) == True
    assert is_same_tree_stack(p4, q4) == True

    # Test case 5: One empty, one not
    p5 = create_tree_from_list([1])
    q5 = None
    assert is_same_tree_recursive(p5, q5) == False
    assert is_same_tree_iterative(p5, q5) == False
    assert is_same_tree_stack(p5, q5) == False

    # Test case 6: Single node trees with same value
    p6 = create_tree_from_list([1])
    q6 = create_tree_from_list([1])
    assert is_same_tree_recursive(p6, q6) == True
    assert is_same_tree_iterative(p6, q6) == True
    assert is_same_tree_stack(p6, q6) == True

    print("All test cases passed!")


if __name__ == "__main__":
    test_is_same_tree()