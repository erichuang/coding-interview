"""
Serialize and Deserialize Binary Tree - LeetCode Problem

Design an algorithm to serialize and deserialize a binary tree. There is no restriction on how your
serialization/deserialization algorithm should work. You just need to ensure that a binary tree
can be serialized to a string and this string can be deserialized to the original tree structure.

Time Complexities:
- All approaches: O(n) for both serialize and deserialize

Space Complexities:
- Preorder/Postorder: O(h) recursion stack + O(n) result
- Level Order: O(w) queue space + O(n) result where w is max width
- Combined approaches: O(n) for storage
"""

from typing import Optional, List, Union
from collections import deque


class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


class CodecPreorder:
    """
    Approach 1: Preorder Traversal (DFS)

    Uses preorder traversal for serialization and recursive reconstruction.
    Most intuitive and commonly used approach.
    """

    def serialize(self, root: Optional[TreeNode]) -> str:
        """
        Encodes a tree to a single string using preorder traversal.

        Time: O(n), Space: O(n)
        """
        def preorder(node):
            if not node:
                vals.append("null")
                return
            vals.append(str(node.val))
            preorder(node.left)
            preorder(node.right)

        vals = []
        preorder(root)
        return ",".join(vals)

    def deserialize(self, data: str) -> Optional[TreeNode]:
        """
        Decodes your encoded data to tree using preorder reconstruction.

        Time: O(n), Space: O(n)
        """
        def build():
            val = next(vals)
            if val == "null":
                return None

            node = TreeNode(int(val))
            node.left = build()
            node.right = build()
            return node

        vals = iter(data.split(","))
        return build()


class CodecLevelOrder:
    """
    Approach 2: Level Order Traversal (BFS)

    Uses BFS with queue for both serialization and deserialization.
    Mirrors the standard tree representation format.
    """

    def serialize(self, root: Optional[TreeNode]) -> str:
        """
        Encodes a tree to a single string using level-order traversal.

        Time: O(n), Space: O(w) where w is maximum width
        """
        if not root:
            return ""

        result = []
        queue: deque = deque([root])

        while queue:
            node = queue.popleft()
            if node:
                result.append(str(node.val))
                # Append children (can be None)
                queue.append(node.left)
                queue.append(node.right)
            else:
                result.append("null")

        # Remove trailing nulls for efficiency
        while result and result[-1] == "null":
            result.pop()

        return ",".join(result)

    def deserialize(self, data: str) -> Optional[TreeNode]:
        """
        Decodes your encoded data to tree using level-order reconstruction.

        Time: O(n), Space: O(w)
        """
        if not data:
            return None

        vals = data.split(",")
        root = TreeNode(int(vals[0]))
        queue = deque([root])
        i = 1

        while queue and i < len(vals):
            node = queue.popleft()

            # Process left child
            if i < len(vals) and vals[i] != "null":
                node.left = TreeNode(int(vals[i]))
                queue.append(node.left)
            i += 1

            # Process right child
            if i < len(vals) and vals[i] != "null":
                node.right = TreeNode(int(vals[i]))
                queue.append(node.right)
            i += 1

        return root


class CodecPostorder:
    """
    Approach 3: Postorder Traversal

    Uses postorder for serialization and reverse reconstruction.
    Demonstrates alternative traversal approach.
    """

    def serialize(self, root: Optional[TreeNode]) -> str:
        """
        Encodes a tree to a single string using postorder traversal.

        Time: O(n), Space: O(n)
        """
        def postorder(node):
            if not node:
                vals.append("null")
                return
            postorder(node.left)
            postorder(node.right)
            vals.append(str(node.val))

        vals = []
        postorder(root)
        return ",".join(vals)

    def deserialize(self, data: str) -> Optional[TreeNode]:
        """
        Decodes your encoded data to tree using reverse postorder.

        Time: O(n), Space: O(n)
        """
        def build():
            val = next(vals)
            if val == "null":
                return None

            node = TreeNode(int(val))
            # Build in reverse order: right first, then left
            node.right = build()
            node.left = build()
            return node

        vals = iter(reversed(data.split(",")))
        return build()


class CodecCompact:
    """
    Approach 4: Compact Representation

    More space-efficient encoding using minimal separators.
    Uses preorder with special encoding.
    """

    def serialize(self, root: Optional[TreeNode]) -> str:
        """
        Encodes a tree compactly using preorder with special markers.

        Time: O(n), Space: O(n)
        """
        def encode(node):
            if not node:
                return "#"
            return str(node.val) + "," + encode(node.left) + "," + encode(node.right)

        return encode(root)

    def deserialize(self, data: str) -> Optional[TreeNode]:
        """
        Decodes compact representation.

        Time: O(n), Space: O(n)
        """
        def decode():
            val = next(vals)
            if val == "#":
                return None

            node = TreeNode(int(val))
            node.left = decode()
            node.right = decode()
            return node

        vals = iter(data.split(","))
        return decode()


class CodecInorderPreorder:
    """
    Approach 5: Combined Inorder and Preorder

    Uses both inorder and preorder traversals for reconstruction.
    More complex but demonstrates how multiple traversals can uniquely determine a tree.
    """

    def serialize(self, root: Optional[TreeNode]) -> str:
        """
        Encodes tree using both inorder and preorder traversals.

        Time: O(n), Space: O(n)
        """
        def inorder(node, result):
            if node:
                inorder(node.left, result)
                result.append(str(node.val))
                inorder(node.right, result)

        def preorder(node, result):
            if node:
                result.append(str(node.val))
                preorder(node.left, result)
                preorder(node.right, result)

        inorder_vals = []
        preorder_vals = []
        inorder(root, inorder_vals)
        preorder(root, preorder_vals)

        return "|".join([",".join(preorder_vals), ",".join(inorder_vals)])

    def deserialize(self, data: str) -> Optional[TreeNode]:
        """
        Reconstructs tree from inorder and preorder traversals.

        Time: O(n), Space: O(n)
        """
        if not data or data == "|":
            return None

        parts = data.split("|")
        if len(parts) != 2:
            return None

        preorder = parts[0].split(",") if parts[0] else []
        inorder = parts[1].split(",") if parts[1] else []

        if not preorder or not inorder:
            return None

        # Convert to integers
        preorder = [int(x) for x in preorder]
        inorder = [int(x) for x in inorder]

        # Create inorder index map for O(1) lookups
        inorder_map = {val: i for i, val in enumerate(inorder)}

        def build(pre_start, pre_end, in_start, in_end):
            if pre_start > pre_end or in_start > in_end:
                return None

            root_val = preorder[pre_start]
            root = TreeNode(root_val)
            root_idx = inorder_map[root_val]

            left_size = root_idx - in_start

            root.left = build(pre_start + 1, pre_start + left_size, in_start, root_idx - 1)
            root.right = build(pre_start + left_size + 1, pre_end, root_idx + 1, in_end)

            return root

        return build(0, len(preorder) - 1, 0, len(inorder) - 1)


def tree_to_list(root: Optional[TreeNode]) -> List[Optional[int]]:
    """Helper function to convert tree to list representation for comparison."""
    if not root:
        return []

    result = []
    queue: deque = deque([root])

    while queue:
        node = queue.popleft()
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


def test_serialization():
    """Test all serialization approaches with various test cases."""
    codecs = [
        ("Preorder", CodecPreorder()),
        ("Level Order", CodecLevelOrder()),
        ("Postorder", CodecPostorder()),
        ("Compact", CodecCompact()),
        ("Inorder+Preorder", CodecInorderPreorder()),
    ]

    # Test case 1: [1,2,3,null,null,4,5]
    root1 = TreeNode(1)
    root1.left = TreeNode(2)
    root1.right = TreeNode(3)
    root1.right.left = TreeNode(4)
    root1.right.right = TreeNode(5)
    expected1 = [1, 2, 3, None, None, 4, 5]

    # Test case 2: Empty tree
    root2 = None
    expected2 = []

    # Test case 3: Single node
    root3 = TreeNode(1)
    expected3 = [1]

    # Test case 4: Left skewed
    root4 = TreeNode(1)
    root4.left = TreeNode(2)
    root4.left.left = TreeNode(3)
    expected4 = [1, 2, None, 3]

    # Test case 5: Right skewed
    root5 = TreeNode(1)
    root5.right = TreeNode(2)
    root5.right.right = TreeNode(3)
    expected5 = [1, None, 2, None, 3]

    # Test case 6: Complete binary tree
    root6 = TreeNode(1)
    root6.left = TreeNode(2)
    root6.right = TreeNode(3)
    root6.left.left = TreeNode(4)
    root6.left.right = TreeNode(5)
    root6.right.left = TreeNode(6)
    root6.right.right = TreeNode(7)
    expected6 = [1, 2, 3, 4, 5, 6, 7]

    test_cases = [
        (root1, expected1, "Standard case [1,2,3,null,null,4,5]"),
        (root2, expected2, "Empty tree"),
        (root3, expected3, "Single node"),
        (root4, expected4, "Left skewed"),
        (root5, expected5, "Right skewed"),
        (root6, expected6, "Complete binary tree"),
    ]

    for i, (root, expected, description) in enumerate(test_cases, 1):
        print(f"\nTest case {i}: {description}")
        print(f"Expected: {expected}")

        for name, codec in codecs:
            try:
                serialized = codec.serialize(root)
                deserialized = codec.deserialize(serialized)
                result = tree_to_list(deserialized)

                status = "PASSED" if result == expected else "FAILED"
                print(f"  {name}: {result} [SERIALIZED: {serialized[:50]}{'...' if len(serialized) > 50 else ''}] [{status}]")
            except Exception as e:
                print(f"  {name}: ERROR - {str(e)}")

    # Performance test with larger tree
    print("\nPerformance test with larger binary tree:")

    # Create a larger balanced tree
    def build_large_tree(depth):
        if depth <= 0:
            return None

        root = TreeNode(depth)
        root.left = build_large_tree(depth - 1)
        root.right = build_large_tree(depth - 1)
        return root

    large_root = build_large_tree(5)  # Tree with depth 5

    for name, codec in codecs[:3]:  # Test first 3 approaches for performance
        try:
            serialized = codec.serialize(large_root)
            deserialized = codec.deserialize(serialized)
            result_size = len(tree_to_list(deserialized))
            print(f"  {name}: Serialized {result_size} nodes, data length: {len(serialized)} chars")
        except Exception as e:
            print(f"  {name}: ERROR - {str(e)}")

    print("\nAll serialization tests completed!")


if __name__ == "__main__":
    test_serialization()