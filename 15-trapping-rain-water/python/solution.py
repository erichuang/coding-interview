from typing import List


def trap(height: List[int]) -> int:
    """
    Calculate how much rain water can be trapped.

    Args:
        height: List representing elevation map

    Returns:
        Total amount of trapped rain water

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not height:
        return 0

    left, right = 0, len(height) - 1
    left_max = right_max = 0
    water_trapped = 0

    while left < right:
        if height[left] < height[right]:
            if height[left] >= left_max:
                left_max = height[left]
            else:
                water_trapped += left_max - height[left]
            left += 1
        else:
            if height[right] >= right_max:
                right_max = height[right]
            else:
                water_trapped += right_max - height[right]
            right -= 1

    return water_trapped


def test_trap():
    """Test cases for trap function."""

    # Test case 1
    height1 = [0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1]
    assert trap(height1) == 6

    # Test case 2
    height2 = [4, 2, 0, 3, 2, 5]
    assert trap(height2) == 9

    # Test case 3 - No water can be trapped
    height3 = [1, 2, 3, 4, 5]
    assert trap(height3) == 0

    # Test case 4 - Single element
    height4 = [5]
    assert trap(height4) == 0

    # Test case 5 - All zeros
    height5 = [0, 0, 0]
    assert trap(height5) == 0

    print("All test cases passed!")


if __name__ == "__main__":
    test_trap()