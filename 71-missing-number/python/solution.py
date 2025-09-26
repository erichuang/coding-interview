from typing import List


def missing_number(nums: List[int]) -> int:
    """
    Find the missing number using mathematical sum approach.

    Args:
        nums: Array of n distinct numbers in range [0, n]

    Returns:
        The missing number

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    n = len(nums)
    expected_sum = n * (n + 1) // 2
    actual_sum = sum(nums)
    return expected_sum - actual_sum


def missing_number_xor(nums: List[int]) -> int:
    """
    Find the missing number using XOR operation.

    Args:
        nums: Array of n distinct numbers in range [0, n]

    Returns:
        The missing number

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    n = len(nums)
    result = 0

    # XOR all numbers from 0 to n
    for i in range(n + 1):
        result ^= i

    # XOR all numbers in the array
    for num in nums:
        result ^= num

    return result


def missing_number_set(nums: List[int]) -> int:
    """
    Find the missing number using hash set approach.

    Args:
        nums: Array of n distinct numbers in range [0, n]

    Returns:
        The missing number

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    n = len(nums)
    num_set = set(nums)

    for i in range(n + 1):
        if i not in num_set:
            return i

    return -1  # Should never reach here


def missing_number_sort(nums: List[int]) -> int:
    """
    Find the missing number using sorting approach.

    Args:
        nums: Array of n distinct numbers in range [0, n]

    Returns:
        The missing number

    Time Complexity: O(n log n)
    Space Complexity: O(1)
    """
    nums.sort()
    n = len(nums)

    # Check if missing number is at the beginning
    if nums[0] != 0:
        return 0

    # Check for the first mismatch
    for i in range(1, n):
        if nums[i] != nums[i - 1] + 1:
            return nums[i - 1] + 1

    # Missing number is at the end
    return n


def main():
    """Test the missing_number functions with example cases."""
    test_cases = [
        ([3, 0, 1], 2),
        ([0, 1], 2),
        ([9, 6, 4, 2, 3, 5, 7, 0, 1], 8),
        ([1], 0),
        ([0], 1),
        ([1, 2], 0),
        ([0, 1, 2, 3, 4, 5, 7], 6),
        ([2, 0], 1),
    ]

    for i, (nums, expected) in enumerate(test_cases):
        result1 = missing_number(nums.copy())
        result2 = missing_number_xor(nums.copy())
        result3 = missing_number_set(nums.copy())
        result4 = missing_number_sort(nums.copy())

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"
        status3 = "✓" if result3 == expected else "✗"
        status4 = "✓" if result4 == expected else "✗"

        print(f"Test {i + 1}: {status1} sum({nums}) = {result1}")
        print(f"         {status2} xor({nums}) = {result2}")
        print(f"         {status3} set({nums}) = {result3}")
        print(f"         {status4} sort({nums}) = {result4}, expected {expected}")


if __name__ == "__main__":
    main()