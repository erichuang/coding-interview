from typing import List


def find_disappeared_numbers(nums: List[int]) -> List[int]:
    """
    Find all disappeared numbers using hash set approach.

    Args:
        nums: Array of n integers where nums[i] is in range [1, n]

    Returns:
        List of missing numbers in range [1, n]

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    n = len(nums)
    present = set(nums)

    missing = []
    for i in range(1, n + 1):
        if i not in present:
            missing.append(i)

    return missing


def find_disappeared_numbers_mark(nums: List[int]) -> List[int]:
    """
    Find all disappeared numbers using marking approach (optimal).

    Args:
        nums: Array of n integers where nums[i] is in range [1, n]

    Returns:
        List of missing numbers in range [1, n]

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    n = len(nums)

    # Mark numbers as present by making indices negative
    for num in nums:
        index = abs(num) - 1  # Convert to 0-based index
        if nums[index] > 0:
            nums[index] = -nums[index]

    # Find indices with positive values (missing numbers)
    missing = []
    for i in range(n):
        if nums[i] > 0:
            missing.append(i + 1)  # Convert back to 1-based

    # Restore original array (optional)
    for i in range(n):
        nums[i] = abs(nums[i])

    return missing


def find_disappeared_numbers_cyclic(nums: List[int]) -> List[int]:
    """
    Find all disappeared numbers using cyclic sort approach.

    Args:
        nums: Array of n integers where nums[i] is in range [1, n]

    Returns:
        List of missing numbers in range [1, n]

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    i = 0
    n = len(nums)

    # Place each number at its correct position
    while i < n:
        correct_pos = nums[i] - 1  # Convert to 0-based index
        if nums[i] != nums[correct_pos]:
            # Swap to place number at correct position
            nums[i], nums[correct_pos] = nums[correct_pos], nums[i]
        else:
            i += 1

    # Find missing numbers
    missing = []
    for i in range(n):
        if nums[i] != i + 1:
            missing.append(i + 1)

    return missing


def find_disappeared_numbers_boolean(nums: List[int]) -> List[int]:
    """
    Find all disappeared numbers using boolean array approach.

    Args:
        nums: Array of n integers where nums[i] is in range [1, n]

    Returns:
        List of missing numbers in range [1, n]

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    n = len(nums)
    present = [False] * (n + 1)  # Index 0 unused

    # Mark present numbers
    for num in nums:
        present[num] = True

    # Find missing numbers
    missing = []
    for i in range(1, n + 1):
        if not present[i]:
            missing.append(i)

    return missing


def main():
    """Test the find_disappeared_numbers functions with example cases."""
    test_cases = [
        ([4, 3, 2, 7, 8, 2, 3, 1], [5, 6]),
        ([1, 1], [2]),
        ([1, 2, 3, 4, 5], []),
        ([2, 2, 2, 2], [1, 3, 4]),
        ([1], []),
        ([2], [1]),
        ([5, 4, 6, 7, 9, 3, 10, 9, 5, 6], [1, 2, 8]),
    ]

    for i, (nums, expected) in enumerate(test_cases):
        result1 = find_disappeared_numbers(nums.copy())
        result2 = find_disappeared_numbers_mark(nums.copy())
        result3 = find_disappeared_numbers_cyclic(nums.copy())
        result4 = find_disappeared_numbers_boolean(nums.copy())

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"
        status3 = "✓" if result3 == expected else "✗"
        status4 = "✓" if result4 == expected else "✗"

        print(f"Test {i + 1}: {status1} set({nums}) = {result1}")
        print(f"         {status2} mark({nums}) = {result2}")
        print(f"         {status3} cyclic({nums}) = {result3}")
        print(f"         {status4} boolean({nums}) = {result4}, expected {expected}")


if __name__ == "__main__":
    main()