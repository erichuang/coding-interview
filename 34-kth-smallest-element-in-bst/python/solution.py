"""
Kth Smallest Element in BST - LeetCode Problem

Given the root of a binary search tree and an integer k, return the kth smallest value (1-indexed) in the tree.

Time Complexities:
- Approach 1 (Recursive Inorder): O(H + k) where H is height
- Approach 2 (Iterative Inorder): O(H + k)
- Approach 3 (Morris Traversal): O(n)
- Approach 4 (Augmented BST): O(H) after O(n) preprocessing

Space Complexities:
- Approach 1: O(H) for recursion stack
- Approach 2: O(H) for explicit stack
- Approach 3: O(1) constant space
- Approach 4: O(n) for storing counts in nodes
"""

from typing import Optional


class TreeNode:
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right


class Solution:
    def kthSmallest(self, root: Optional[TreeNode], k: int) -> int:
        """
        Approach 1: Recursive Inorder Traversal

        Uses recursive inorder traversal to visit nodes in sorted order.
        Stops when we reach the kth element.

        Time: O(H + k), Space: O(H)
        """
        self.count = 0
        self.result = 0

        def inorder(node: Optional[TreeNode]) -> None:
            if not node or self.count >= k:
                return

            # Visit left subtree
            inorder(node.left)

            # Process current node
            self.count += 1
            if self.count == k:
                self.result = node.val
                return

            # Visit right subtree
            inorder(node.right)

        inorder(root)
        return self.result

    def kthSmallestIterative(self, root: Optional[TreeNode], k: int) -> int:
        """
        Approach 2: Iterative Inorder Traversal

        Uses stack-based inorder traversal to visit nodes in sorted order.
        More memory efficient than recursive approach.

        Time: O(H + k), Space: O(H)
        """
        stack = []
        count = 0
        current = root

        while stack or current:
            # Go to leftmost node
            while current:
                stack.append(current)
                current = current.left

            # Process current node
            current = stack.pop()
            count += 1

            if count == k:
                return current.val

            # Move to right subtree
            current = current.right

        return -1  # Should never reach here with valid input

    def kthSmallestMorris(self, root: Optional[TreeNode], k: int) -> int:
        """
        Approach 3: Morris Traversal (Inorder without recursion/stack)

        Performs inorder traversal without using extra space by
        temporarily modifying tree structure (threading).

        Time: O(n), Space: O(1)
        """
        count = 0
        current = root

        while current:
            if not current.left:
                # Process current node
                count += 1
                if count == k:
                    return current.val
                current = current.right
            else:
                # Find inorder predecessor
                predecessor = current.left
                while predecessor.right and predecessor.right != current:
                    predecessor = predecessor.right

                if not predecessor.right:
                    # Make current the right child of its inorder predecessor
                    predecessor.right = current
                    current = current.left
                else:
                    # Revert the changes made
                    predecessor.right = None
                    count += 1
                    if count == k:
                        return current.val
                    current = current.right

        return -1  # Should never reach here with valid input

    def kthSmallestOptimized(self, root: Optional[TreeNode], k: int) -> int:
        """
        Approach 4: Early termination with counter

        Similar to iterative but with optimized early termination.

        Time: O(H + k), Space: O(H)
        """
        def inorder_generator(node: Optional[TreeNode]):
            """Generator that yields nodes in inorder sequence."""
            if node:
                yield from inorder_generator(node.left)
                yield node.val
                yield from inorder_generator(node.right)

        # Get kth element from generator
        for i, val in enumerate(inorder_generator(root), 1):
            if i == k:
                return val

        return -1  # Should never reach here with valid input


class AugmentedTreeNode:
    """Enhanced TreeNode that stores count of nodes in subtree."""
    def __init__(self, val=0, left=None, right=None):
        self.val = val
        self.left = left
        self.right = right
        self.count = 1  # Count of nodes in subtree rooted at this node


class AugmentedBST:
    """
    Approach 4: Augmented BST with subtree counts

    Each node stores the count of nodes in its subtree.
    This allows O(H) kth smallest queries after O(n) preprocessing.
    """

    def __init__(self, root: Optional[TreeNode]):
        """Convert regular BST to augmented BST."""
        self.root = self._convert_to_augmented(root)

    def _convert_to_augmented(self, node: Optional[TreeNode]) -> Optional[AugmentedTreeNode]:
        """Convert regular tree to augmented tree with counts."""
        if not node:
            return None

        aug_node = AugmentedTreeNode(node.val)
        aug_node.left = self._convert_to_augmented(node.left)
        aug_node.right = self._convert_to_augmented(node.right)

        # Calculate count for this subtree
        left_count = aug_node.left.count if aug_node.left else 0
        right_count = aug_node.right.count if aug_node.right else 0
        aug_node.count = 1 + left_count + right_count

        return aug_node

    def kth_smallest(self, k: int) -> int:
        """
        Find kth smallest element using subtree counts.

        Time: O(H), Space: O(1)
        """
        node = self.root

        while node:
            left_count = node.left.count if node.left else 0

            if k <= left_count:
                # kth smallest is in left subtree
                node = node.left
            elif k == left_count + 1:
                # Current node is the kth smallest
                return node.val
            else:
                # kth smallest is in right subtree
                k -= (left_count + 1)
                node = node.right

        return -1  # Should never reach here with valid input


def test_kth_smallest():
    """Test function with various test cases."""
    solution = Solution()

    # Test case 1: [3,1,4,null,2], k=1
    root1 = TreeNode(3)
    root1.left = TreeNode(1)
    root1.right = TreeNode(4)
    root1.left.right = TreeNode(2)

    print("Test case 1: [3,1,4,null,2], k=1")
    print(f"  Recursive: {solution.kthSmallest(root1, 1)}")  # Expected: 1
    print(f"  Iterative: {solution.kthSmallestIterative(root1, 1)}")  # Expected: 1
    print(f"  Morris: {solution.kthSmallestMorris(root1, 1)}")  # Expected: 1
    print(f"  Optimized: {solution.kthSmallestOptimized(root1, 1)}")  # Expected: 1

    # Test augmented BST
    aug_bst1 = AugmentedBST(root1)
    print(f"  Augmented BST: {aug_bst1.kth_smallest(1)}")  # Expected: 1

    # Test case 2: [5,3,6,2,4,null,null,1], k=3
    root2 = TreeNode(5)
    root2.left = TreeNode(3)
    root2.right = TreeNode(6)
    root2.left.left = TreeNode(2)
    root2.left.right = TreeNode(4)
    root2.left.left.left = TreeNode(1)

    print("\nTest case 2: [5,3,6,2,4,null,null,1], k=3")
    print(f"  Recursive: {solution.kthSmallest(root2, 3)}")  # Expected: 3
    print(f"  Iterative: {solution.kthSmallestIterative(root2, 3)}")  # Expected: 3
    print(f"  Morris: {solution.kthSmallestMorris(root2, 3)}")  # Expected: 3
    print(f"  Optimized: {solution.kthSmallestOptimized(root2, 3)}")  # Expected: 3

    # Test augmented BST
    aug_bst2 = AugmentedBST(root2)
    print(f"  Augmented BST: {aug_bst2.kth_smallest(3)}")  # Expected: 3

    # Test case 3: Single node, k=1
    root3 = TreeNode(1)
    print("\nTest case 3: [1], k=1")
    print(f"  Recursive: {solution.kthSmallest(root3, 1)}")  # Expected: 1
    print(f"  Iterative: {solution.kthSmallestIterative(root3, 1)}")  # Expected: 1
    print(f"  Morris: {solution.kthSmallestMorris(root3, 1)}")  # Expected: 1

    # Test case 4: Right skewed tree
    root4 = TreeNode(1)
    root4.right = TreeNode(2)
    root4.right.right = TreeNode(3)
    root4.right.right.right = TreeNode(4)

    print("\nTest case 4: Right skewed [1,null,2,null,3,null,4], k=4")
    print(f"  Recursive: {solution.kthSmallest(root4, 4)}")  # Expected: 4
    print(f"  Iterative: {solution.kthSmallestIterative(root4, 4)}")  # Expected: 4
    print(f"  Morris: {solution.kthSmallestMorris(root4, 4)}")  # Expected: 4

    # Test case 5: Left skewed tree
    root5 = TreeNode(4)
    root5.left = TreeNode(3)
    root5.left.left = TreeNode(2)
    root5.left.left.left = TreeNode(1)

    print("\nTest case 5: Left skewed [4,3,null,2,null,1], k=2")
    print(f"  Recursive: {solution.kthSmallest(root5, 2)}")  # Expected: 2
    print(f"  Iterative: {solution.kthSmallestIterative(root5, 2)}")  # Expected: 2
    print(f"  Morris: {solution.kthSmallestMorris(root5, 2)}")  # Expected: 2

    # Test case 6: Complete BST
    root6 = TreeNode(4)
    root6.left = TreeNode(2)
    root6.right = TreeNode(6)
    root6.left.left = TreeNode(1)
    root6.left.right = TreeNode(3)
    root6.right.left = TreeNode(5)
    root6.right.right = TreeNode(7)

    print("\nTest case 6: Complete BST [4,2,6,1,3,5,7], k=5")
    print(f"  Recursive: {solution.kthSmallest(root6, 5)}")  # Expected: 5
    print(f"  Iterative: {solution.kthSmallestIterative(root6, 5)}")  # Expected: 5
    print(f"  Morris: {solution.kthSmallestMorris(root6, 5)}")  # Expected: 5

    # Test edge case: k = total nodes
    print("\nTest case 7: Complete BST [4,2,6,1,3,5,7], k=7 (largest)")
    print(f"  Recursive: {solution.kthSmallest(root6, 7)}")  # Expected: 7
    print(f"  Iterative: {solution.kthSmallestIterative(root6, 7)}")  # Expected: 7
    print(f"  Morris: {solution.kthSmallestMorris(root6, 7)}")  # Expected: 7

    # Performance comparison for larger tree
    print("\nPerformance test with larger BST (values 1-15):")

    # Create a balanced BST with values 1-15
    def build_balanced_bst(values):
        if not values:
            return None

        mid = len(values) // 2
        root = TreeNode(values[mid])
        root.left = build_balanced_bst(values[:mid])
        root.right = build_balanced_bst(values[mid+1:])
        return root

    large_root = build_balanced_bst(list(range(1, 16)))

    print(f"  Finding 8th smallest in BST with 15 nodes:")
    print(f"  Recursive: {solution.kthSmallest(large_root, 8)}")  # Expected: 8
    print(f"  Iterative: {solution.kthSmallestIterative(large_root, 8)}")  # Expected: 8
    print(f"  Morris: {solution.kthSmallestMorris(large_root, 8)}")  # Expected: 8

    # Test augmented BST with larger tree
    aug_bst_large = AugmentedBST(large_root)
    print(f"  Augmented BST: {aug_bst_large.kth_smallest(8)}")  # Expected: 8


if __name__ == "__main__":
    test_kth_smallest()