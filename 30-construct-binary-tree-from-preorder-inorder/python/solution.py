from typing import List, Optional, Dict, Union


# Definition for a binary tree node
class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


def build_tree_optimized(preorder: List[int], inorder: List[int]) -> Optional[TreeNode]:
    """
    Build binary tree from preorder and inorder traversals using HashMap.

    Args:
        preorder: Preorder traversal array
        inorder: Inorder traversal array

    Returns:
        Root node of the constructed binary tree

    Time Complexity: O(n) where n is the number of nodes
    Space Complexity: O(n) for HashMap and recursion stack
    """
    # Create HashMap for O(1) inorder index lookup
    inorder_map: Dict[int, int] = {val: i for i, val in enumerate(inorder)}
    preorder_idx = [0]  # Use list to maintain reference across recursive calls

    def build_helper(left: int, right: int) -> Optional[TreeNode]:
        if left > right:
            return None

        # Root is the next element in preorder
        root_val = preorder[preorder_idx[0]]
        preorder_idx[0] += 1

        root = TreeNode(root_val)

        # Find root position in inorder
        root_idx = inorder_map[root_val]

        # Build left subtree first (preorder: root -> left -> right)
        root.left = build_helper(left, root_idx - 1)
        # Build right subtree
        root.right = build_helper(root_idx + 1, right)

        return root

    return build_helper(0, len(inorder) - 1)


def build_tree_basic(preorder: List[int], inorder: List[int]) -> Optional[TreeNode]:
    """
    Build binary tree from preorder and inorder traversals using linear search.

    Args:
        preorder: Preorder traversal array
        inorder: Inorder traversal array

    Returns:
        Root node of the constructed binary tree

    Time Complexity: O(n²) in worst case
    Space Complexity: O(h) where h is the height of the tree
    """
    if not preorder or not inorder:
        return None

    # Root is the first element in preorder
    root_val = preorder[0]
    root = TreeNode(root_val)

    # Find root position in inorder
    root_idx = inorder.index(root_val)

    # Split arrays for left and right subtrees
    left_inorder = inorder[:root_idx]
    right_inorder = inorder[root_idx + 1:]

    left_preorder = preorder[1:1 + len(left_inorder)]
    right_preorder = preorder[1 + len(left_inorder):]

    # Recursively build left and right subtrees
    root.left = build_tree_basic(left_preorder, left_inorder)
    root.right = build_tree_basic(right_preorder, right_inorder)

    return root


def build_tree_iterative(preorder: List[int], inorder: List[int]) -> Optional[TreeNode]:
    """
    Build binary tree from preorder and inorder traversals using iterative approach.

    Args:
        preorder: Preorder traversal array
        inorder: Inorder traversal array

    Returns:
        Root node of the constructed binary tree

    Time Complexity: O(n)
    Space Complexity: O(n) for stack and HashMap
    """
    if not preorder or not inorder:
        return None

    # Create HashMap for inorder indices
    inorder_map = {val: i for i, val in enumerate(inorder)}

    root = TreeNode(preorder[0])
    stack = [root]
    preorder_idx = 1

    for i in range(1, len(preorder)):
        node_val = preorder[i]
        node = TreeNode(node_val)
        parent = stack[-1]

        # If this node should be left child
        if inorder_map[node_val] < inorder_map[parent.val]:
            parent.left = node
        else:
            # Find the correct parent for right child
            while (stack and
                   inorder_map[node_val] > inorder_map[stack[-1].val]):
                parent = stack.pop()
            parent.right = node

        stack.append(node)

    return root


# Helper functions for testing
def preorder_traversal(root: Optional[TreeNode]) -> List[int]:
    """Get preorder traversal of tree."""
    if not root:
        return []
    result = []
    result.append(root.val)
    result.extend(preorder_traversal(root.left))
    result.extend(preorder_traversal(root.right))
    return result


def inorder_traversal(root: Optional[TreeNode]) -> List[int]:
    """Get inorder traversal of tree."""
    if not root:
        return []
    result = []
    result.extend(inorder_traversal(root.left))
    result.append(root.val)
    result.extend(inorder_traversal(root.right))
    return result


def tree_to_list(root: Optional[TreeNode]) -> List[Optional[int]]:
    """Convert tree to level-order list representation."""
    if not root:
        return []

    result = []
    queue: List[Optional[TreeNode]] = [root]

    while queue:
        node = queue.pop(0)
        if node:
            result.append(node.val)
            queue.append(node.left)
            queue.append(node.right)
        else:
            result.append(None)

    # Remove trailing None values
    while result and result[-1] is None:
        result.pop()

    return result


# Test cases
def test_build_tree():
    """Test the tree construction functions."""

    # Test case 1: Standard case
    preorder1 = [3, 9, 20, 15, 7]
    inorder1 = [9, 3, 15, 20, 7]

    # Test case 2: Single node
    preorder2 = [-1]
    inorder2 = [-1]

    # Test case 3: Left skewed tree
    preorder3 = [1, 2, 3]
    inorder3 = [3, 2, 1]

    # Test case 4: Right skewed tree
    preorder4 = [1, 2, 3]
    inorder4 = [1, 2, 3]

    # Test case 5: Complete binary tree
    preorder5 = [1, 2, 4, 5, 3, 6, 7]
    inorder5 = [4, 2, 5, 1, 6, 3, 7]

    test_cases = [
        (preorder1, inorder1, "Standard case"),
        (preorder2, inorder2, "Single node"),
        (preorder3, inorder3, "Left skewed"),
        (preorder4, inorder4, "Right skewed"),
        (preorder5, inorder5, "Complete tree")
    ]

    functions = [
        ("Optimized", build_tree_optimized),
        ("Basic", build_tree_basic),
        ("Iterative", build_tree_iterative)
    ]

    for i, (preorder, inorder, description) in enumerate(test_cases):
        print(f"Test case {i + 1}: {description}")
        print(f"  Input: preorder={preorder}, inorder={inorder}")

        for name, func in functions:
            try:
                root = func(preorder.copy(), inorder.copy())

                # Verify the constructed tree
                result_preorder = preorder_traversal(root)
                result_inorder = inorder_traversal(root)

                if result_preorder == preorder and result_inorder == inorder:
                    tree_repr = tree_to_list(root)
                    print(f"  {name}: PASSED - {tree_repr}")
                else:
                    print(f"  {name}: FAILED - incorrect tree construction")
                    print(f"    Expected preorder: {preorder}, got: {result_preorder}")
                    print(f"    Expected inorder: {inorder}, got: {result_inorder}")
            except Exception as e:
                print(f"  {name}: ERROR - {e}")
        print()

    print("Tree construction tests completed!")


if __name__ == "__main__":
    test_build_tree()