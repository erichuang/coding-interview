from typing import Optional


class ListNode:
    """Definition for singly-linked list node."""
    def __init__(self, x):
        self.val = x
        self.next: Optional['ListNode'] = None


def get_intersection_node(headA: Optional[ListNode], headB: Optional[ListNode]) -> Optional[ListNode]:
    """
    Find the intersection node of two linked lists.

    Args:
        headA: Head of first linked list
        headB: Head of second linked list

    Returns:
        Intersection node or None if no intersection

    Time Complexity: O(m + n)
    Space Complexity: O(1)
    """
    if not headA or not headB:
        return None

    # Initialize two pointers
    pA, pB = headA, headB

    # Traverse both lists
    while pA != pB:
        # When pA reaches end, redirect to headB
        # When pB reaches end, redirect to headA
        pA = pA.next if pA else headB
        pB = pB.next if pB else headA

    return pA  # Either intersection node or None


def create_intersected_lists(listA_vals, listB_vals, skipA, skipB, intersectVal):
    """Helper function to create intersected linked lists for testing."""
    # Create intersection part if it exists
    intersection = None
    if intersectVal != 0:
        intersection = ListNode(intersectVal)
        current = intersection
        # Add remaining nodes after intersection (using listA as reference)
        remaining_A = listA_vals[skipA + 1:]
        for val in remaining_A:
            current.next = ListNode(val)
            current = current.next

    # Create listA
    headA = None
    if skipA > 0:
        headA = ListNode(listA_vals[0])
        current = headA
        for i in range(1, skipA):
            current.next = ListNode(listA_vals[i])
            current = current.next
        if intersection:
            current.next = intersection
    else:
        headA = intersection

    # Create listB
    headB = None
    if skipB > 0:
        headB = ListNode(listB_vals[0])
        current = headB
        for i in range(1, skipB):
            current.next = ListNode(listB_vals[i])
            current = current.next
        if intersection:
            current.next = intersection
    else:
        headB = intersection

    return headA, headB, intersection


def test_get_intersection_node():
    """Test cases for get_intersection_node function."""

    # Test case 1: Intersection at value 8
    headA1, headB1, expected1 = create_intersected_lists([4, 1, 8, 4, 5], [5, 6, 1, 8, 4, 5], 2, 3, 8)
    result1 = get_intersection_node(headA1, headB1)
    assert result1 == expected1 and (result1.val == 8 if result1 else False)

    # Test case 2: No intersection
    headA2, headB2, expected2 = create_intersected_lists([2, 6, 4], [1, 5], 3, 2, 0)
    result2 = get_intersection_node(headA2, headB2)
    assert result2 == expected2 == None

    print("All test cases passed!")


if __name__ == "__main__":
    test_get_intersection_node()