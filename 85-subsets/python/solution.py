from typing import List


def subsets(nums: List[int]) -> List[List[int]]:
    """
    Generate all possible subsets using backtracking.

    Args:
        nums: List of unique integers

    Returns:
        List of all possible subsets

    Time Complexity: O(2^n × n) - Generate 2^n subsets, each taking O(n) to construct
    Space Complexity: O(2^n × n) - Store 2^n subsets
    """
    result = []

    def backtrack(start: int, current_subset: List[int]):
        # Add current subset to result (make a copy)
        result.append(current_subset[:])

        # Try including each remaining element
        for i in range(start, len(nums)):
            # Include nums[i]
            current_subset.append(nums[i])

            # Recurse with next elements
            backtrack(i + 1, current_subset)

            # Backtrack
            current_subset.pop()

    backtrack(0, [])
    return result


def subsets_iterative(nums: List[int]) -> List[List[int]]:
    """
    Generate all possible subsets using iterative approach.

    Time Complexity: O(2^n × n)
    Space Complexity: O(2^n × n)
    """
    result = [[]]  # Start with empty subset

    for num in nums:
        # For each existing subset, create a new subset by adding current number
        new_subsets = []
        for subset in result:
            new_subsets.append(subset + [num])
        result.extend(new_subsets)

    return result


def subsets_bit_manipulation(nums: List[int]) -> List[List[int]]:
    """
    Generate all possible subsets using bit manipulation.
    Each subset corresponds to a binary number.

    Time Complexity: O(2^n × n)
    Space Complexity: O(2^n × n)
    """
    n = len(nums)
    result = []

    # Generate all numbers from 0 to 2^n - 1
    for i in range(2 ** n):
        subset = []
        # Check each bit position
        for j in range(n):
            # If j-th bit is set, include nums[j]
            if i & (1 << j):
                subset.append(nums[j])
        result.append(subset)

    return result


def main():
    """Test the subsets functions with example cases."""
    test_cases = [
        [1, 2, 3],
        [0],
        [1, 2],
        [],
        [4, 4, 4, 1, 4],  # This will test with duplicates (though problem states unique)
    ]

    for i, nums in enumerate(test_cases):
        # Remove duplicates if any for fair comparison
        unique_nums = list(set(nums)) if nums else []

        result1 = subsets(unique_nums[:])
        result2 = subsets_iterative(unique_nums[:])
        result3 = subsets_bit_manipulation(unique_nums[:])

        # Sort for comparison (order may vary)
        for result in [result1, result2, result3]:
            result.sort()

        status1 = "✓"
        status2 = "✓" if result1 == result2 else "✗"
        status3 = "✓" if result1 == result3 else "✗"

        print(f"Test {i+1}:")
        print(f"  Input:           {nums}")
        if nums != unique_nums:
            print(f"  Unique nums:     {unique_nums}")
        print(f"  Backtrack:       {len(result1)} subsets {status1}")
        print(f"  Iterative:       {len(result2)} subsets {status2}")
        print(f"  Bit manipulation: {len(result3)} subsets {status3}")
        if len(unique_nums) <= 3:  # Only show full results for small inputs
            print(f"  All subsets:     {result1}")
        print()


if __name__ == "__main__":
    main()