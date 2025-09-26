from typing import List


def three_sum(nums: List[int]) -> List[List[int]]:
    """
    Find all unique triplets in the array that sum to zero.

    Args:
        nums: List of integers

    Returns:
        List of lists containing unique triplets that sum to zero

    Time Complexity: O(n²)
    Space Complexity: O(1) excluding output array
    """
    nums.sort()
    result = []
    n = len(nums)

    for i in range(n - 2):
        # Skip duplicates for the first number
        if i > 0 and nums[i] == nums[i - 1]:
            continue

        left, right = i + 1, n - 1
        target = -nums[i]

        while left < right:
            current_sum = nums[left] + nums[right]

            if current_sum == target:
                result.append([nums[i], nums[left], nums[right]])

                # Skip duplicates for second number
                while left < right and nums[left] == nums[left + 1]:
                    left += 1

                # Skip duplicates for third number
                while left < right and nums[right] == nums[right - 1]:
                    right -= 1

                left += 1
                right -= 1
            elif current_sum < target:
                left += 1
            else:
                right -= 1

    return result


def test_three_sum():
    """Test cases for three_sum function."""

    # Test case 1
    result1 = three_sum([-1, 0, 1, 2, -1, -4])
    expected1 = [[-1, -1, 2], [-1, 0, 1]]
    assert sorted(result1) == sorted(expected1)

    # Test case 2
    result2 = three_sum([0, 1, 1])
    expected2 = []
    assert result2 == expected2

    # Test case 3
    result3 = three_sum([0, 0, 0])
    expected3 = [[0, 0, 0]]
    assert result3 == expected3

    print("All test cases passed!")


if __name__ == "__main__":
    test_three_sum()