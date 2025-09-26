from typing import List


def merge_sort(nums: List[int]) -> List[int]:
    """
    Sort an array using the merge sort algorithm.

    Args:
        nums: List of integers to sort

    Returns:
        Sorted list in ascending order

    Time Complexity: O(n log n)
    Space Complexity: O(n)
    """
    if len(nums) <= 1:
        return nums.copy()

    # Divide: Split array into two halves
    mid = len(nums) // 2
    left = merge_sort(nums[:mid])
    right = merge_sort(nums[mid:])

    # Conquer: Merge the sorted halves
    return merge(left, right)


def merge(left: List[int], right: List[int]) -> List[int]:
    """
    Merge two sorted arrays into a single sorted array.

    Args:
        left: First sorted array
        right: Second sorted array

    Returns:
        Merged sorted array
    """
    result = []
    i = j = 0

    # Compare elements and merge in sorted order
    while i < len(left) and j < len(right):
        if left[i] <= right[j]:
            result.append(left[i])
            i += 1
        else:
            result.append(right[j])
            j += 1

    # Add remaining elements from left array
    while i < len(left):
        result.append(left[i])
        i += 1

    # Add remaining elements from right array
    while j < len(right):
        result.append(right[j])
        j += 1

    return result


def main():
    """Test the merge_sort function with example cases."""
    test_cases = [
        ([5, 2, 3, 1], [1, 2, 3, 5]),
        ([5, 1, 1, 2, 0, 0], [0, 0, 1, 1, 2, 5]),
        ([1], [1]),
        ([], []),
        ([3, 2, 1], [1, 2, 3]),
        ([1, 2, 3], [1, 2, 3]),
        ([5, 4, 3, 2, 1], [1, 2, 3, 4, 5]),
        ([1, 3, 2, 4], [1, 2, 3, 4]),
    ]

    for i, (nums, expected) in enumerate(test_cases):
        result = merge_sort(nums)
        status = "✓" if result == expected else "✗"
        print(f"Test {i + 1}: {status} merge_sort({nums}) = {result}, expected {expected}")


if __name__ == "__main__":
    main()