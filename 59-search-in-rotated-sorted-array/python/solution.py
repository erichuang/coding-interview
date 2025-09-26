from typing import List


def search(nums: List[int], target: int) -> int:
    """
    Search for a target value in a rotated sorted array.

    Args:
        nums: Rotated sorted array with distinct values
        target: Target value to search for

    Returns:
        Index of target if found, -1 otherwise

    Time Complexity: O(log n)
    Space Complexity: O(1)
    """
    left, right = 0, len(nums) - 1

    while left <= right:
        mid = (left + right) // 2

        if nums[mid] == target:
            return mid

        # Determine which half is properly sorted
        if nums[left] <= nums[mid]:  # Left half is sorted
            # Check if target is in the sorted left half
            if nums[left] <= target < nums[mid]:
                right = mid - 1
            else:
                left = mid + 1
        else:  # Right half is sorted
            # Check if target is in the sorted right half
            if nums[mid] < target <= nums[right]:
                left = mid + 1
            else:
                right = mid - 1

    return -1


def main():
    """Test the search function with example cases."""
    test_cases = [
        ([4, 5, 6, 7, 0, 1, 2], 0, 4),
        ([4, 5, 6, 7, 0, 1, 2], 3, -1),
        ([1], 0, -1),
        ([1], 1, 0),
        ([1, 3], 3, 1),
        ([3, 1], 1, 1),
        ([5, 1, 3], 3, 2),
    ]

    for i, (nums, target, expected) in enumerate(test_cases):
        result = search(nums, target)
        status = "✓" if result == expected else "✗"
        print(f"Test {i + 1}: {status} search({nums}, {target}) = {result}, expected {expected}")


if __name__ == "__main__":
    main()