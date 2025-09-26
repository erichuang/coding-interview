from typing import List
import heapq
import random


def find_kth_largest(nums: List[int], k: int) -> int:
    """
    Find the kth largest element using quickselect algorithm.

    Args:
        nums: List of integers
        k: Position of the largest element to find (1-indexed)

    Returns:
        The kth largest element

    Time Complexity: O(n) average, O(n²) worst case
    Space Complexity: O(1)
    """
    def quickselect(left: int, right: int, k_smallest: int) -> int:
        """
        Returns the k-smallest element in nums[left:right+1].
        """
        # Base case: the list contains only one element
        if left == right:
            return nums[left]

        # Select a random pivot_index
        pivot_index = random.randint(left, right)

        # Partition around pivot and get its final position
        pivot_index = partition(left, right, pivot_index)

        # The pivot is in its final sorted position
        if k_smallest == pivot_index:
            return nums[k_smallest]
        # Go left
        elif k_smallest < pivot_index:
            return quickselect(left, pivot_index - 1, k_smallest)
        # Go right
        else:
            return quickselect(pivot_index + 1, right, k_smallest)

    def partition(left: int, right: int, pivot_index: int) -> int:
        """
        Partition nums[left:right+1] around nums[pivot_index].
        """
        pivot_value = nums[pivot_index]
        # Move pivot to end
        nums[pivot_index], nums[right] = nums[right], nums[pivot_index]

        # Partition: move all smaller elements to the left
        store_index = left
        for i in range(left, right):
            if nums[i] < pivot_value:
                nums[store_index], nums[i] = nums[i], nums[store_index]
                store_index += 1

        # Move pivot to its final place
        nums[right], nums[store_index] = nums[store_index], nums[right]
        return store_index

    # kth largest is (n-k)th smallest (0-indexed)
    return quickselect(0, len(nums) - 1, len(nums) - k)


def find_kth_largest_heap(nums: List[int], k: int) -> int:
    """
    Find the kth largest element using min heap approach.

    Time Complexity: O(n log k)
    Space Complexity: O(k)
    """
    heap = []

    for num in nums:
        heapq.heappush(heap, num)
        if len(heap) > k:
            heapq.heappop(heap)

    return heap[0]


def main():
    """Test the find_kth_largest function with example cases."""
    test_cases = [
        ([3, 2, 1, 5, 6, 4], 2, 5),
        ([3, 2, 3, 1, 2, 4, 5, 5, 6], 4, 4),
        ([1], 1, 1),
        ([1, 2], 1, 2),
        ([1, 2], 2, 1),
        ([2, 1], 1, 2),
        ([3, 2, 1, 5, 6, 4], 1, 6),
        ([3, 2, 1, 5, 6, 4], 6, 1),
    ]

    for i, (nums, k, expected) in enumerate(test_cases):
        # Test quickselect approach
        result1 = find_kth_largest(nums.copy(), k)
        status1 = "✓" if result1 == expected else "✗"

        # Test heap approach
        result2 = find_kth_largest_heap(nums.copy(), k)
        status2 = "✓" if result2 == expected else "✗"

        print(f"Test {i + 1}: {status1} quickselect({nums}, {k}) = {result1}")
        print(f"         {status2} heap({nums}, {k}) = {result2}, expected {expected}")


if __name__ == "__main__":
    main()