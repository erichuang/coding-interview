from typing import List


def rotate(nums: List[int], k: int) -> None:
    """
    Rotate array to the right by k steps in-place.

    Args:
        nums: List of integers to rotate
        k: Number of steps to rotate right

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    n = len(nums)
    k = k % n  # Handle k > n

    if k == 0:
        return

    # Reverse entire array
    reverse(nums, 0, n - 1)

    # Reverse first k elements
    reverse(nums, 0, k - 1)

    # Reverse remaining elements
    reverse(nums, k, n - 1)


def reverse(nums: List[int], start: int, end: int) -> None:
    """Helper function to reverse array elements between start and end indices."""
    while start < end:
        nums[start], nums[end] = nums[end], nums[start]
        start += 1
        end -= 1


def test_rotate():
    """Test cases for rotate function."""

    # Test case 1
    nums1 = [1, 2, 3, 4, 5, 6, 7]
    rotate(nums1, 3)
    assert nums1 == [5, 6, 7, 1, 2, 3, 4]

    # Test case 2
    nums2 = [-1, -100, 3, 99]
    rotate(nums2, 2)
    assert nums2 == [3, 99, -1, -100]

    # Test case 3 - k > length
    nums3 = [1, 2, 3]
    rotate(nums3, 4)  # Same as k = 1
    assert nums3 == [3, 1, 2]

    # Test case 4 - k = 0
    nums4 = [1, 2, 3]
    rotate(nums4, 0)
    assert nums4 == [1, 2, 3]

    print("All test cases passed!")


if __name__ == "__main__":
    test_rotate()