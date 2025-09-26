from typing import Optional


class ListNode:
    """Definition for singly-linked list node."""
    def __init__(self, val=0, next=None):
        self.val = val
        self.next = next


def remove_nth_from_end(head: Optional[ListNode], n: int) -> Optional[ListNode]:
    """
    Remove nth node from end of linked list.

    Args:
        head: Head of the linked list
        n: Position from end to remove (1-indexed)

    Returns:
        Head of modified linked list

    Time Complexity: O(L) where L is list length
    Space Complexity: O(1)
    """
    # Create dummy head to handle edge case where we remove the first node
    dummy = ListNode(0)
    dummy.next = head

    # Initialize two pointers
    fast = dummy
    slow = dummy

    # Move fast pointer n+1 steps ahead
    for _ in range(n + 1):
        fast = fast.next

    # Move both pointers until fast reaches the end
    while fast:
        fast = fast.next
        slow = slow.next

    # Remove the nth node from end
    slow.next = slow.next.next

    return dummy.next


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


def test_remove_nth_from_end():
    """Test cases for remove_nth_from_end function."""

    # Test case 1: [1,2,3,4,5], n=2 -> [1,2,3,5]
    head1 = array_to_list([1, 2, 3, 4, 5])
    result1 = remove_nth_from_end(head1, 2)
    assert list_to_array(result1) == [1, 2, 3, 5]

    # Test case 2: [1], n=1 -> []
    head2 = array_to_list([1])
    result2 = remove_nth_from_end(head2, 1)
    assert list_to_array(result2) == []

    # Test case 3: [1,2], n=1 -> [1]
    head3 = array_to_list([1, 2])
    result3 = remove_nth_from_end(head3, 1)
    assert list_to_array(result3) == [1]

    # Test case 4: [1,2], n=2 -> [2]
    head4 = array_to_list([1, 2])
    result4 = remove_nth_from_end(head4, 2)
    assert list_to_array(result4) == [2]

    print("All test cases passed!")


if __name__ == "__main__":
    test_remove_nth_from_end()