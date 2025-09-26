from typing import List


def max_area(height: List[int]) -> int:
    """
    Find the maximum area of water that can be contained.

    Args:
        height: List of heights representing vertical lines

    Returns:
        Maximum area of water that can be contained

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    left, right = 0, len(height) - 1
    max_water = 0

    while left < right:
        # Calculate current area
        width = right - left
        current_area = width * min(height[left], height[right])
        max_water = max(max_water, current_area)

        # Move the pointer with smaller height
        if height[left] < height[right]:
            left += 1
        else:
            right -= 1

    return max_water


def test_max_area():
    """Test cases for max_area function."""

    assert max_area([1, 8, 6, 2, 5, 4, 8, 3, 7]) == 49
    assert max_area([1, 1]) == 1
    assert max_area([4, 3, 2, 1, 4]) == 16
    assert max_area([1, 2, 1]) == 2

    print("All test cases passed!")


if __name__ == "__main__":
    test_max_area()