from typing import List


def quick_sort(nums: List[int]) -> List[int]:
    """
    Sort an array using the quicksort algorithm.

    Args:
        nums: List of integers to sort

    Returns:
        Sorted list in ascending order

    Time Complexity: O(n log n) average, O(n²) worst case
    Space Complexity: O(log n) average, O(n) worst case
    """
    # Create a copy to avoid modifying the original array
    result = nums.copy()
    _quick_sort_helper(result, 0, len(result) - 1)
    return result


def _quick_sort_helper(nums: List[int], low: int, high: int) -> None:
    """
    Recursive helper function for quicksort.

    Args:
        nums: Array to sort (modified in-place)
        low: Starting index of the subarray
        high: Ending index of the subarray
    """
    if low < high:
        # Partition the array and get the pivot index
        pivot_index = partition(nums, low, high)

        # Recursively sort elements before and after partition
        _quick_sort_helper(nums, low, pivot_index - 1)
        _quick_sort_helper(nums, pivot_index + 1, high)


def partition(nums: List[int], low: int, high: int) -> int:
    """
    Partition function that places pivot in correct position.

    Args:
        nums: Array to partition
        low: Starting index
        high: Ending index (pivot element)

    Returns:
        Index of the pivot in its correct position
    """
    # Choose the rightmost element as pivot
    pivot = nums[high]

    # Index of smaller element (indicates right position of pivot)
    i = low - 1

    for j in range(low, high):
        # If current element is smaller than or equal to pivot
        if nums[j] <= pivot:
            i += 1
            nums[i], nums[j] = nums[j], nums[i]

    # Place pivot in correct position
    nums[i + 1], nums[high] = nums[high], nums[i + 1]
    return i + 1


def main():
    """Test the quick_sort function with example cases."""
    test_cases = [
        ([3, 6, 8, 10, 1, 2, 1], [1, 1, 2, 3, 6, 8, 10]),
        ([5, 1, 1, 2, 0, 0], [0, 0, 1, 1, 2, 5]),
        ([1], [1]),
        ([], []),
        ([5, 4, 3, 2, 1], [1, 2, 3, 4, 5]),
        ([1, 2, 3, 4, 5], [1, 2, 3, 4, 5]),
        ([2, 1, 3], [1, 2, 3]),
        ([1, 3, 2, 4], [1, 2, 3, 4]),
    ]

    for i, (nums, expected) in enumerate(test_cases):
        result = quick_sort(nums)
        status = "✓" if result == expected else "✗"
        print(f"Test {i + 1}: {status} quick_sort({nums}) = {result}, expected {expected}")


if __name__ == "__main__":
    main()