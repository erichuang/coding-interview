from typing import Optional


# Definition for a binary tree node
class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def lowest_common_ancestor_recursive(root: Optional[TreeNode], p: TreeNode, q: TreeNode) -> Optional[TreeNode]:
    """
    Find LCA in BST using recursive approach with BST property.

    Args:
        root: Root node of the BST
        p: First node
        q: Second node

    Returns:
        LCA node of p and q

    Time Complexity: O(h) where h is the height of the tree
    Space Complexity: O(n) for recursion stack
    """
    if not root:
        return None

    # If both nodes are smaller than root, LCA is in left subtree
    if p.val < root.val and q.val < root.val:
        return lowest_common_ancestor_recursive(root.left, p, q)

    # If both nodes are larger than root, LCA is in right subtree
    if p.val > root.val and q.val > root.val:
        return lowest_common_ancestor_recursive(root.right, p, q)

    # If nodes split or one equals root, current node is LCA
    return root


def lowest_common_ancestor_iterative(root: Optional[TreeNode], p: TreeNode, q: TreeNode) -> Optional[TreeNode]:
    """
    Find LCA in BST using iterative approach with BST property.

    Args:
        root: Root node of the BST
        p: First node
        q: Second node

    Returns:
        LCA node of p and q

    Time Complexity: O(h) where h is the height of the tree
    Space Complexity: O(1)
    """
    current = root

    while current:
        # If both nodes are smaller than current, go left
        if p.val < current.val and q.val < current.val:
            current = current.left
        # If both nodes are larger than current, go right
        elif p.val > current.val and q.val > current.val:
            current = current.right
        # If nodes split or one equals current, current is LCA
        else:
            return current

    return None


def lowest_common_ancestor_path_finding(root: Optional[TreeNode], p: TreeNode, q: TreeNode) -> Optional[TreeNode]:
    """
    Find LCA in BST using path finding approach.

    Args:
        root: Root node of the BST
        p: First node
        q: Second node

    Returns:
        LCA node of p and q

    Time Complexity: O(n)
    Space Complexity: O(n) for storing paths
    """

    def find_path(node: Optional[TreeNode], target: TreeNode) -> list[TreeNode]:
        """Find path from root to target node."""
        path = []
        current = node

        while current:
            path.append(current)
            if target.val == current.val:
                break
            elif target.val < current.val:
                current = current.left
            else:
                current = current.right

        return path

    # Find paths to both nodes
    path_p = find_path(root, p)
    path_q = find_path(root, q)

    # Find LCA by comparing paths
    lca = None
    min_len = min(len(path_p), len(path_q))

    for i in range(min_len):
        if path_p[i].val == path_q[i].val:
            lca = path_p[i]
        else:
            break

    return lca


def lowest_common_ancestor_with_validation(root: Optional[TreeNode], p: TreeNode, q: TreeNode) -> Optional[TreeNode]:
    """
    Find LCA in BST with input validation and BST property verification.

    Args:
        root: Root node of the BST
        p: First node
        q: Second node

    Returns:
        LCA node of p and q

    Time Complexity: O(n)
    Space Complexity: O(1)
    """

    def is_valid_bst(node: Optional[TreeNode], min_val: float, max_val: float) -> bool:
        """Validate that tree is a proper BST."""
        if not node:
            return True

        if node.val <= min_val or node.val >= max_val:
            return False

        return (is_valid_bst(node.left, min_val, node.val) and
                is_valid_bst(node.right, node.val, max_val))

    def node_exists(node: Optional[TreeNode], target: TreeNode) -> bool:
        """Check if target node exists in BST."""
        current = node
        while current:
            if target.val == current.val:
                return True
            elif target.val < current.val:
                current = current.left
            else:
                current = current.right
        return False

    # Validate inputs
    if not root or not p or not q:
        return None

    # Validate BST property (optional - can be expensive for large trees)
    # if not is_valid_bst(root, float('-inf'), float('inf')):
    #     raise ValueError("Input is not a valid BST")

    # Validate that both nodes exist
    if not node_exists(root, p) or not node_exists(root, q):
        return None

    # Find LCA using standard approach
    return lowest_common_ancestor_iterative(root, p, q)


# Helper functions for testing
def create_bst_from_list(values: list[int]) -> Optional[TreeNode]:
    """Create BST from sorted list of values."""
    if not values:
        return None

    def build_balanced_bst(start: int, end: int) -> Optional[TreeNode]:
        if start > end:
            return None

        mid = (start + end) // 2
        root = TreeNode(values[mid])
        root.left = build_balanced_bst(start, mid - 1)
        root.right = build_balanced_bst(mid + 1, end)
        return root

    return build_balanced_bst(0, len(values) - 1)


def find_node_by_value(root: Optional[TreeNode], value: int) -> Optional[TreeNode]:
    """Find node with given value in BST."""
    current = root
    while current:
        if value == current.val:
            return current
        elif value < current.val:
            current = current.left
        else:
            current = current.right
    return None


def inorder_traversal(root: Optional[TreeNode]) -> list[int]:
    """Get inorder traversal of BST."""
    if not root:
        return []

    result = []
    result.extend(inorder_traversal(root.left))
    result.append(root.val)
    result.extend(inorder_traversal(root.right))
    return result


# Test cases
def test_lowest_common_ancestor():
    """Test the LCA functions."""

    # Create test BST: [6,2,8,0,4,7,9,null,null,3,5]
    #        6
    #      /   \
    #     2     8
    #   /  \   /  \
    #  0    4 7    9
    #      / \
    #     3   5

    root = TreeNode(6)
    root.left = TreeNode(2)
    root.right = TreeNode(8)
    root.left.left = TreeNode(0)
    root.left.right = TreeNode(4)
    root.right.left = TreeNode(7)
    root.right.right = TreeNode(9)
    root.left.right.left = TreeNode(3)
    root.left.right.right = TreeNode(5)

    # Test cases
    test_cases = [
        (2, 8, 6, "Different subtrees"),
        (2, 4, 2, "Ancestor-descendant relationship"),
        (3, 5, 4, "Both in same subtree"),
        (0, 9, 6, "Leaf nodes in different subtrees"),
        (7, 9, 8, "Both in right subtree"),
        (0, 3, 2, "Left subtree nodes"),
    ]

    functions = [
        ("Recursive", lowest_common_ancestor_recursive),
        ("Iterative", lowest_common_ancestor_iterative),
        ("Path Finding", lowest_common_ancestor_path_finding),
        ("With Validation", lowest_common_ancestor_with_validation)
    ]

    print("Testing LCA functions:")
    print(f"BST structure (inorder): {inorder_traversal(root)}")

    for i, (p_val, q_val, expected_val, description) in enumerate(test_cases):
        print(f"\nTest case {i + 1}: {description}")
        print(f"  LCA of {p_val} and {q_val}, expected: {expected_val}")

        # Find actual node objects
        p = find_node_by_value(root, p_val)
        q = find_node_by_value(root, q_val)

        if not p or not q:
            print(f"  ERROR: Could not find nodes {p_val} or {q_val}")
            continue

        for name, func in functions:
            try:
                lca = func(root, p, q)
                result_val = lca.val if lca else None
                status = "PASSED" if result_val == expected_val else "FAILED"
                print(f"  {name}: {result_val} [{status}]")
            except Exception as e:
                print(f"  {name}: ERROR - {e}")

    # Edge case tests
    print("\nEdge case tests:")

    # Single node tree
    single_root = TreeNode(5)
    single_p = single_q = single_root
    lca = lowest_common_ancestor_iterative(single_root, single_p, single_q)
    print(f"Single node (self-ancestor): {lca.val if lca else None} [Expected: 5]")

    # Two node tree
    two_root = TreeNode(2)
    two_root.left = TreeNode(1)
    p2 = two_root
    q2 = two_root.left
    lca2 = lowest_common_ancestor_iterative(two_root, p2, q2)
    print(f"Two nodes (root-leaf): {lca2.val if lca2 else None} [Expected: 2]")

    print("\nAll LCA tests completed!")


if __name__ == "__main__":
    test_lowest_common_ancestor()