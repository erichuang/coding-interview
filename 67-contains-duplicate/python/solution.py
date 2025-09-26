from typing import List
from collections import Counter


def contains_duplicate(nums: List[int]) -> bool:
    """
    Check if array contains duplicate using hash set approach.

    Args:
        nums: List of integers

    Returns:
        True if array contains duplicate, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    seen = set()
    for num in nums:
        if num in seen:
            return True
        seen.add(num)
    return False


def contains_duplicate_sorting(nums: List[int]) -> bool:
    """
    Check if array contains duplicate using sorting approach.

    Time Complexity: O(n log n)
    Space Complexity: O(1) - If in-place sorting
    """
    if len(nums) <= 1:
        return False

    nums_sorted = sorted(nums)

    for i in range(1, len(nums_sorted)):
        if nums_sorted[i] == nums_sorted[i - 1]:
            return True

    return False


def contains_duplicate_counter(nums: List[int]) -> bool:
    """
    Check if array contains duplicate using Counter.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    counter = Counter(nums)
    return any(count > 1 for count in counter.values())


def contains_duplicate_set_length(nums: List[int]) -> bool:
    """
    Check if array contains duplicate by comparing lengths.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    return len(nums) != len(set(nums))


def main():
    """Test the contains_duplicate functions with example cases."""
    test_cases = [
        ([1, 2, 3, 1], True),
        ([1, 2, 3, 4], False),
        ([1, 1, 1, 3, 3, 4, 3, 2, 4, 2], True),
        ([1], False),
        ([], False),
        ([1, 2], False),
        ([2, 2], True),
        ([1, 2, 3, 4, 5, 6, 7, 8, 9, 0], False),
    ]

    for i, (nums, expected) in enumerate(test_cases):
        result1 = contains_duplicate(nums.copy())
        result2 = contains_duplicate_sorting(nums.copy())
        result3 = contains_duplicate_counter(nums.copy())
        result4 = contains_duplicate_set_length(nums.copy())

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"
        status3 = "✓" if result3 == expected else "✗"
        status4 = "✓" if result4 == expected else "✗"

        print(f"Test {i + 1}: {status1} set({nums}) = {result1}")
        print(f"         {status2} sorting({nums}) = {result2}")
        print(f"         {status3} counter({nums}) = {result3}")
        print(f"         {status4} set_length({nums}) = {result4}, expected {expected}")


if __name__ == "__main__":
    main()