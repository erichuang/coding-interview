from typing import List


def two_sum(nums: List[int], target: int) -> List[int]:
    """
    Find two numbers in the array that add up to the target.

    Args:
        nums: List of integers
        target: Target sum

    Returns:
        List containing indices of the two numbers that add up to target

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    # Hash map to store number -> index mapping
    num_to_index = {}

    for i, num in enumerate(nums):
        complement = target - num

        # Check if complement exists in hash map
        if complement in num_to_index:
            return [num_to_index[complement], i]

        # Store current number and its index
        num_to_index[num] = i

    # Should never reach here based on problem constraints
    return []


def test_two_sum():
    """Test cases for two_sum function."""

    # Test case 1
    assert two_sum([2, 7, 11, 15], 9) == [0, 1]

    # Test case 2
    assert two_sum([3, 2, 4], 6) == [1, 2]

    # Test case 3
    assert two_sum([3, 3], 6) == [0, 1]

    print("All test cases passed!")


if __name__ == "__main__":
    test_two_sum()