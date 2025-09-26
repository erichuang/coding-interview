from typing import Optional


class ListNode:
    """Definition for singly-linked list node."""
    def __init__(self, val=0, next=None):
        self.val = val
        self.next: Optional['ListNode'] = next


def is_palindrome(head: Optional[ListNode]) -> bool:
    """
    Check if a linked list is a palindrome.

    Args:
        head: Head of the linked list

    Returns:
        True if the list is a palindrome, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not head or not head.next:
        return True

    # Find the middle of the linked list
    slow: Optional[ListNode] = head
    fast: Optional[ListNode] = head
    while fast and fast.next and fast.next.next:
        slow = slow.next if slow else None
        fast = fast.next.next if fast else None

    # Reverse the second half
    second_half = reverse_list(slow.next if slow else None)

    # Compare first half with reversed second half
    first_half: Optional[ListNode] = head
    while second_half and first_half:
        if first_half.val != second_half.val:
            return False
        first_half = first_half.next
        second_half = second_half.next

    return True


def reverse_list(head: Optional[ListNode]) -> Optional[ListNode]:
    """Reverse a linked list and return the new head."""
    prev = None
    current = head

    while current:
        next_temp = current.next
        current.next = prev
        prev = current
        current = next_temp

    return prev


def create_list(vals):
    """Helper function to create a linked list from values."""
    if not vals:
        return None

    head = ListNode(vals[0])
    current = head
    for val in vals[1:]:
        current.next = ListNode(val)
        current = current.next

    return head


def test_is_palindrome():
    """Test cases for is_palindrome function."""

    # Test case 1: Palindrome with even length
    head1 = create_list([1, 2, 2, 1])
    assert is_palindrome(head1) == True

    # Test case 2: Not a palindrome
    head2 = create_list([1, 2])
    assert is_palindrome(head2) == False

    # Test case 3: Single node (palindrome)
    head3 = create_list([1])
    assert is_palindrome(head3) == True

    # Test case 4: Palindrome with odd length
    head4 = create_list([1, 2, 3, 2, 1])
    assert is_palindrome(head4) == True

    # Test case 5: Empty list
    head5 = None
    assert is_palindrome(head5) == True

    # Test case 6: Palindrome with repeated values
    head6 = create_list([0, 0])
    assert is_palindrome(head6) == True

    print("All test cases passed!")


if __name__ == "__main__":
    test_is_palindrome()