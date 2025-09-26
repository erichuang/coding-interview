from typing import List


def product_except_self(nums: List[int]) -> List[int]:
    """
    Return array where each element is product of all other elements.

    Args:
        nums: List of integers

    Returns:
        List where answer[i] = product of all nums except nums[i]

    Time Complexity: O(n)
    Space Complexity: O(1) excluding output array
    """
    n = len(nums)
    result = [1] * n

    # First pass: calculate left products
    for i in range(1, n):
        result[i] = result[i - 1] * nums[i - 1]

    # Second pass: calculate right products and multiply with left products
    right_product = 1
    for i in range(n - 1, -1, -1):
        result[i] *= right_product
        right_product *= nums[i]

    return result


def test_product_except_self():
    """Test cases for product_except_self function."""

    # Test case 1
    result1 = product_except_self([1, 2, 3, 4])
    expected1 = [24, 12, 8, 6]
    assert result1 == expected1

    # Test case 2
    result2 = product_except_self([-1, 1, 0, -3, 3])
    expected2 = [0, 0, 9, 0, 0]
    assert result2 == expected2

    # Test case 3
    result3 = product_except_self([2, 3])
    expected3 = [3, 2]
    assert result3 == expected3

    print("All test cases passed!")


if __name__ == "__main__":
    test_product_except_self()