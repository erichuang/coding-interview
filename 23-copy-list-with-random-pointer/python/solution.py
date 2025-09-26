from typing import Optional, Dict


class Node:
    """Definition for a Node with next and random pointers."""
    def __init__(self, x: int, next: Optional['Node'] = None, random: Optional['Node'] = None):
        self.val = int(x)
        self.next = next
        self.random = random


def copy_random_list(head: Optional[Node]) -> Optional[Node]:
    """
    Create a deep copy of linked list with random pointers using HashMap.

    Args:
        head: Head of the original linked list

    Returns:
        Head of the copied linked list

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not head:
        return None

    # Dictionary to map old nodes to new nodes
    old_to_new: Dict[Node, Node] = {}

    # First pass: create all new nodes
    current = head
    while current:
        old_to_new[current] = Node(current.val)
        current = current.next

    # Second pass: set next and random pointers
    current = head
    while current:
        new_node = old_to_new[current]
        if current.next:
            new_node.next = old_to_new[current.next]
        if current.random:
            new_node.random = old_to_new[current.random]
        current = current.next

    return old_to_new[head]


def copy_random_list_interweaving(head: Optional[Node]) -> Optional[Node]:
    """
    Create a deep copy using interweaving approach (O(1) extra space).

    Time Complexity: O(n)
    Space Complexity: O(1) extra space
    """
    if not head:
        return None

    # Step 1: Create new nodes and interweave them
    current = head
    while current:
        new_node = Node(current.val)
        new_node.next = current.next
        current.next = new_node
        current = new_node.next

    # Step 2: Set random pointers for new nodes
    current = head
    while current:
        if current.random and current.next:
            current.next.random = current.random.next
        current = current.next.next if current.next else None

    # Step 3: Extract the copied list
    dummy = Node(0)
    copied_current = dummy
    current = head

    while current:
        # Extract the copied node
        copied_node = current.next
        if copied_node:
            copied_current.next = copied_node
            copied_current = copied_node

            # Restore original list
            current.next = copied_node.next
        current = current.next

    return dummy.next


def create_list_with_random(values, random_indices):
    """
    Helper function to create a linked list with random pointers.

    Args:
        values: List of node values
        random_indices: List of indices for random pointers (None for null)
    """
    if not values:
        return None

    # Create all nodes
    nodes = [Node(val) for val in values]

    # Set next pointers
    for i in range(len(nodes) - 1):
        nodes[i].next = nodes[i + 1]

    # Set random pointers
    for i, random_idx in enumerate(random_indices):
        if random_idx is not None:
            nodes[i].random = nodes[random_idx]

    return nodes[0]


def compare_lists(head1: Optional[Node], head2: Optional[Node]) -> bool:
    """Compare two lists to check if they are deep copies."""
    if not head1 and not head2:
        return True
    if not head1 or not head2:
        return False

    # Check if they are the same reference (not a deep copy)
    if head1 is head2:
        return False

    current1, current2 = head1, head2
    nodes1, nodes2 = [], []

    # Collect all nodes and build index mappings
    while current1:
        nodes1.append(current1)
        current1 = current1.next

    while current2:
        nodes2.append(current2)
        current2 = current2.next

    if len(nodes1) != len(nodes2):
        return False

    # Check values and structure
    for i in range(len(nodes1)):
        if nodes1[i].val != nodes2[i].val:
            return False

        # Check random pointer structure
        if nodes1[i].random is None and nodes2[i].random is None:
            continue
        elif nodes1[i].random is None or nodes2[i].random is None:
            return False
        else:
            # Find index of random pointer in original list
            random_idx1 = nodes1.index(nodes1[i].random)
            random_idx2 = nodes2.index(nodes2[i].random)
            if random_idx1 != random_idx2:
                return False

    return True


def test_copy_random_list():
    """Test cases for copy_random_list function."""

    # Test case 1: List with random pointers
    head1 = create_list_with_random([7, 13, 11, 10, 1], [None, 0, 4, 2, 0])
    copied1 = copy_random_list(head1)
    assert compare_lists(head1, copied1)

    # Test case 2: Simple list
    head2 = create_list_with_random([1, 2], [1, 1])
    copied2 = copy_random_list(head2)
    assert compare_lists(head2, copied2)

    # Test case 3: List with null random pointers
    head3 = create_list_with_random([3, 3, 3], [None, 0, None])
    copied3 = copy_random_list(head3)
    assert compare_lists(head3, copied3)

    # Test case 4: Empty list
    copied4 = copy_random_list(None)
    assert copied4 is None

    # Test interweaving approach
    head5 = create_list_with_random([7, 13, 11, 10, 1], [None, 0, 4, 2, 0])
    copied5 = copy_random_list_interweaving(head5)
    assert compare_lists(head5, copied5)

    print("All test cases passed!")


if __name__ == "__main__":
    test_copy_random_list()