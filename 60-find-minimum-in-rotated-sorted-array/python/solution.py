from typing import List


def find_min(nums: List[int]) -> int:
    """
    Find the minimum element in a rotated sorted array.

    Args:
        nums: Rotated sorted array with unique elements

    Returns:
        Minimum element in the array

    Time Complexity: O(log n)
    Space Complexity: O(1)
    """
    left, right = 0, len(nums) - 1

    # If array is not rotated, first element is minimum
    if nums[left] <= nums[right]:
        return nums[left]

    while left < right:
        mid = (left + right) // 2

        # If mid element is greater than rightmost element,
        # minimum must be in the right half
        if nums[mid] > nums[right]:
            left = mid + 1
        # If mid element is less than or equal to rightmost element,
        # minimum is in the left half (including mid)
        else:
            right = mid

    return nums[left]


def main():
    """Test the find_min function with example cases."""
    test_cases = [
        ([3, 4, 5, 1, 2], 1),
        ([4, 5, 6, 7, 0, 1, 2], 0),
        ([11, 13, 15, 17], 11),
        ([1], 1),
        ([2, 1], 1),
        ([1, 2], 1),
        ([3, 1, 2], 1),
        ([2, 3, 1], 1),
    ]

    for i, (nums, expected) in enumerate(test_cases):
        result = find_min(nums)
        status = "✓" if result == expected else "✗"
        print(f"Test {i + 1}: {status} find_min({nums}) = {result}, expected {expected}")


if __name__ == "__main__":
    main()