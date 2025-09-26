from typing import List


def single_number(nums: List[int]) -> int:
    """
    Find the single number that appears only once using XOR operation.

    Args:
        nums: List of integers where every element appears twice except one

    Returns:
        The single number that appears only once

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    result = 0
    for num in nums:
        result ^= num
    return result


def single_number_set(nums: List[int]) -> int:
    """
    Find the single number using a hash set approach.

    Args:
        nums: List of integers where every element appears twice except one

    Returns:
        The single number that appears only once

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    seen = set()

    for num in nums:
        if num in seen:
            seen.remove(num)
        else:
            seen.add(num)

    return seen.pop()  # The remaining element


def single_number_math(nums: List[int]) -> int:
    """
    Find the single number using mathematical approach.

    Formula: 2 * sum(unique_numbers) - sum(all_numbers) = single_number

    Args:
        nums: List of integers where every element appears twice except one

    Returns:
        The single number that appears only once

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    unique_nums = set(nums)
    return 2 * sum(unique_nums) - sum(nums)


def main():
    """Test the single_number functions with example cases."""
    test_cases = [
        ([2, 2, 1], 1),
        ([4, 1, 2, 1, 2], 4),
        ([1], 1),
        ([7, 3, 7], 3),
        ([0, 1, 0], 1),
        ([-1, -1, 2], 2),
        ([5, 5, 3, 3, 9, 9, 7], 7),
    ]

    for i, (nums, expected) in enumerate(test_cases):
        result1 = single_number(nums.copy())
        result2 = single_number_set(nums.copy())
        result3 = single_number_math(nums.copy())

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"
        status3 = "✓" if result3 == expected else "✗"

        print(f"Test {i + 1}: {status1} xor({nums}) = {result1}")
        print(f"         {status2} set({nums}) = {result2}")
        print(f"         {status3} math({nums}) = {result3}, expected {expected}")


if __name__ == "__main__":
    main()