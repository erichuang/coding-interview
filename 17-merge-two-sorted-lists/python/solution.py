from typing import Optional


class ListNode:
    """Definition for singly-linked list node."""
    def __init__(self, val=0, next=None):
        self.val = val
        self.next = next


def merge_two_lists(list1: Optional[ListNode], list2: Optional[ListNode]) -> Optional[ListNode]:
    """
    Merge two sorted linked lists.

    Args:
        list1: Head of first sorted linked list
        list2: Head of second sorted linked list

    Returns:
        Head of merged sorted linked list

    Time Complexity: O(n + m)
    Space Complexity: O(1)
    """
    # Create a dummy head to simplify logic
    dummy = ListNode(0)
    current = dummy

    # Merge the two lists
    while list1 and list2:
        if list1.val <= list2.val:
            current.next = list1
            list1 = list1.next
        else:
            current.next = list2
            list2 = list2.next
        current = current.next

    # Attach remaining nodes
    current.next = list1 if list1 else list2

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


def test_merge_two_lists():
    """Test cases for merge_two_lists function."""

    # Test case 1: [1,2,4] + [1,3,4] = [1,1,2,3,4,4]
    list1 = array_to_list([1, 2, 4])
    list2 = array_to_list([1, 3, 4])
    merged = merge_two_lists(list1, list2)
    assert list_to_array(merged) == [1, 1, 2, 3, 4, 4]

    # Test case 2: [] + [] = []
    list1 = array_to_list([])
    list2 = array_to_list([])
    merged = merge_two_lists(list1, list2)
    assert list_to_array(merged) == []

    # Test case 3: [] + [0] = [0]
    list1 = array_to_list([])
    list2 = array_to_list([0])
    merged = merge_two_lists(list1, list2)
    assert list_to_array(merged) == [0]

    print("All test cases passed!")


if __name__ == "__main__":
    test_merge_two_lists()