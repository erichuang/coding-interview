from typing import List


def first_missing_positive(nums: List[int]) -> int:
    """
    Find the first missing positive integer.

    Args:
        nums: List of integers

    Returns:
        First missing positive integer

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    n = len(nums)

    # First pass: mark presence of numbers 1 to n
    for i in range(n):
        # Place each positive integer x at index x-1
        while 1 <= nums[i] <= n and nums[nums[i] - 1] != nums[i]:
            # Swap nums[i] with nums[nums[i] - 1]
            nums[nums[i] - 1], nums[i] = nums[i], nums[nums[i] - 1]

    # Second pass: find first missing positive
    for i in range(n):
        if nums[i] != i + 1:
            return i + 1

    # If all positions 1 to n are filled, answer is n + 1
    return n + 1


def test_first_missing_positive():
    """Test cases for first_missing_positive function."""

    assert first_missing_positive([1, 2, 0]) == 3
    assert first_missing_positive([3, 4, -1, 1]) == 2
    assert first_missing_positive([7, 8, 9, 11, 12]) == 1
    assert first_missing_positive([1]) == 2
    assert first_missing_positive([2]) == 1
    assert first_missing_positive([1, 2, 3]) == 4

    print("All test cases passed!")


if __name__ == "__main__":
    test_first_missing_positive()