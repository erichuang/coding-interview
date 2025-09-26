import heapq
from typing import List, Optional


class ListNode:
    """Definition for singly-linked list node."""
    def __init__(self, val=0, next=None):
        self.val = val
        self.next: Optional['ListNode'] = next


def merge_k_lists(lists: List[Optional[ListNode]]) -> Optional[ListNode]:
    """
    Merge k sorted linked lists using divide and conquer.

    Args:
        lists: Array of k sorted linked lists

    Returns:
        Head of the merged sorted linked list

    Time Complexity: O(N log k) where N is total nodes, k is number of lists
    Space Complexity: O(log k) for recursion stack
    """
    if not lists:
        return None

    return merge_k_lists_helper(lists, 0, len(lists) - 1)


def merge_k_lists_helper(lists: List[Optional[ListNode]], start: int, end: int) -> Optional[ListNode]:
    """Helper function for divide and conquer approach."""
    if start == end:
        return lists[start]

    if start > end:
        return None

    mid = (start + end) // 2
    left = merge_k_lists_helper(lists, start, mid)
    right = merge_k_lists_helper(lists, mid + 1, end)

    return merge_two_lists(left, right)


def merge_two_lists(l1: Optional[ListNode], l2: Optional[ListNode]) -> Optional[ListNode]:
    """Merge two sorted linked lists."""
    dummy = ListNode(0)
    current = dummy

    while l1 and l2:
        if l1.val <= l2.val:
            current.next = l1
            l1 = l1.next
        else:
            current.next = l2
            l2 = l2.next
        current = current.next

    # Append remaining nodes
    current.next = l1 or l2

    return dummy.next


def merge_k_lists_heap(lists: List[Optional[ListNode]]) -> Optional[ListNode]:
    """
    Alternative solution using min heap.

    Time Complexity: O(N log k)
    Space Complexity: O(k)
    """
    if not lists:
        return None

    # Custom comparison for ListNode in heap
    class ListNodeWrapper:
        def __init__(self, node: Optional[ListNode], index: int):
            self.node = node
            self.index = index

        def __lt__(self, other):
            if self.node is None:
                return False
            if other.node is None:
                return True
            return self.node.val < other.node.val

    heap = []

    # Add head of each non-empty list to heap
    for i, head in enumerate(lists):
        if head:
            heapq.heappush(heap, ListNodeWrapper(head, i))

    dummy = ListNode(0)
    current: ListNode = dummy

    while heap:
        # Get the node with minimum value
        wrapper = heapq.heappop(heap)
        node = wrapper.node

        if node:
            current.next = node
            current = node

        # If this node has a next node, add it to heap
        if node and node.next:
            heapq.heappush(heap, ListNodeWrapper(node.next, wrapper.index))

    return dummy.next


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


def list_to_array(head):
    """Helper function to convert linked list to array for testing."""
    result = []
    current = head
    while current:
        result.append(current.val)
        current = current.next
    return result


def test_merge_k_lists():
    """Test cases for merge_k_lists function."""

    # Test case 1: Multiple non-empty lists
    lists1 = [
        create_list([1, 4, 5]),
        create_list([1, 3, 4]),
        create_list([2, 6])
    ]
    result1 = merge_k_lists(lists1)
    expected1 = [1, 1, 2, 3, 4, 4, 5, 6]
    assert list_to_array(result1) == expected1

    # Test case 2: Empty lists array
    lists2 = []
    result2 = merge_k_lists(lists2)
    assert result2 is None

    # Test case 3: Array with empty list
    lists3 = [[]]
    result3 = merge_k_lists([None])
    assert result3 is None

    # Test case 4: Single list
    lists4 = [create_list([1, 2, 3])]
    result4 = merge_k_lists(lists4)
    expected4 = [1, 2, 3]
    assert list_to_array(result4) == expected4

    # Test heap-based solution
    lists5 = [
        create_list([1, 4, 5]),
        create_list([1, 3, 4]),
        create_list([2, 6])
    ]
    result5 = merge_k_lists_heap(lists5)
    expected5 = [1, 1, 2, 3, 4, 4, 5, 6]
    assert list_to_array(result5) == expected5

    print("All test cases passed!")


if __name__ == "__main__":
    test_merge_k_lists()