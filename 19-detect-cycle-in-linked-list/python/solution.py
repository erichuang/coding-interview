from typing import Optional


class ListNode:
    """Definition for singly-linked list node."""
    def __init__(self, x):
        self.val = x
        self.next = None


def has_cycle(head: Optional[ListNode]) -> bool:
    """
    Detect if linked list has a cycle using Floyd's algorithm.

    Args:
        head: Head of the linked list

    Returns:
        True if cycle exists, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not head or not head.next:
        return False

    # Initialize slow and fast pointers
    slow = head
    fast = head.next

    # Move pointers at different speeds
    while slow != fast:
        if not fast or not fast.next:
            return False
        slow = slow.next
        fast = fast.next.next

    return True


def create_cycle_list(vals, pos):
    """Helper function to create a linked list with cycle for testing."""
    if not vals:
        return None

    head = ListNode(vals[0])
    current = head
    nodes = [head]

    # Create the list
    for val in vals[1:]:
        current.next = ListNode(val)
        current = current.next
        nodes.append(current)

    # Create cycle if pos is valid
    if pos >= 0 and pos < len(nodes):
        current.next = nodes[pos]

    return head


def test_has_cycle():
    """Test cases for has_cycle function."""

    # Test case 1: [3,2,0,-4] with cycle at position 1
    head1 = create_cycle_list([3, 2, 0, -4], 1)
    assert has_cycle(head1) == True

    # Test case 2: [1,2] with cycle at position 0
    head2 = create_cycle_list([1, 2], 0)
    assert has_cycle(head2) == True

    # Test case 3: [1] with no cycle
    head3 = create_cycle_list([1], -1)
    assert has_cycle(head3) == False

    # Test case 4: Empty list
    head4 = create_cycle_list([], -1)
    assert has_cycle(head4) == False

    # Test case 5: [1,2,3] with no cycle
    head5 = create_cycle_list([1, 2, 3], -1)
    assert has_cycle(head5) == False

    print("All test cases passed!")


if __name__ == "__main__":
    test_has_cycle()