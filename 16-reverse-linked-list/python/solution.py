from typing import Optional


class ListNode:
    """Definition for singly-linked list node."""
    def __init__(self, val=0, next=None):
        self.val = val
        self.next = next


def reverse_list(head: Optional[ListNode]) -> Optional[ListNode]:
    """
    Reverse a singly linked list.

    Args:
        head: Head of the linked list

    Returns:
        Head of the reversed linked list

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    prev = None
    current = head

    while current:
        next_temp = current.next  # Store next node
        current.next = prev       # Reverse the link
        prev = current           # Move prev forward
        current = next_temp      # Move current forward

    return prev  # prev is now the new head


def list_to_array(head: Optional[ListNode]) -> list:
    """Helper function to convert linked list to array for testing."""
    result = []
    current = head
    while current:
        result.append(current.val)
        current = current.next
    return result


def array_to_list(arr: list) -> Optional[ListNode]:
    """Helper function to convert array to linked list for testing."""
    if not arr:
        return None

    head = ListNode(arr[0])
    current = head
    for val in arr[1:]:
        current.next = ListNode(val)
        current = current.next

    return head


def test_reverse_list():
    """Test cases for reverse_list function."""

    # Test case 1: [1,2,3,4,5] -> [5,4,3,2,1]
    head1 = array_to_list([1, 2, 3, 4, 5])
    reversed1 = reverse_list(head1)
    assert list_to_array(reversed1) == [5, 4, 3, 2, 1]

    # Test case 2: [1,2] -> [2,1]
    head2 = array_to_list([1, 2])
    reversed2 = reverse_list(head2)
    assert list_to_array(reversed2) == [2, 1]

    # Test case 3: [] -> []
    head3 = array_to_list([])
    reversed3 = reverse_list(head3)
    assert list_to_array(reversed3) == []

    # Test case 4: [1] -> [1]
    head4 = array_to_list([1])
    reversed4 = reverse_list(head4)
    assert list_to_array(reversed4) == [1]

    print("All test cases passed!")


if __name__ == "__main__":
    test_reverse_list()