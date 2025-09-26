from typing import List


def permute(nums: List[int]) -> List[List[int]]:
    """
    Generate all possible permutations of distinct integers.

    Args:
        nums: List of distinct integers

    Returns:
        List of all possible permutations

    Time Complexity: O(n × n!) - Generate n! permutations, each taking O(n) to construct
    Space Complexity: O(n) - Recursion depth and used array
    """
    result = []
    used = [False] * len(nums)

    def backtrack(current_permutation: List[int]):
        # Base case: permutation is complete
        if len(current_permutation) == len(nums):
            result.append(current_permutation[:])  # Make a copy
            return

        # Try each unused number
        for i in range(len(nums)):
            if not used[i]:
                # Choose
                current_permutation.append(nums[i])
                used[i] = True

                # Explore
                backtrack(current_permutation)

                # Unchoose (backtrack)
                current_permutation.pop()
                used[i] = False

    backtrack([])
    return result


def permute_swap(nums: List[int]) -> List[List[int]]:
    """
    Alternative implementation using swapping approach.

    Time Complexity: O(n × n!)
    Space Complexity: O(n) - Recursion depth only
    """
    result = []

    def backtrack(start: int):
        # Base case: permutation is complete
        if start == len(nums):
            result.append(nums[:])  # Make a copy
            return

        # Try each number for current position
        for i in range(start, len(nums)):
            # Swap current number to start position
            nums[start], nums[i] = nums[i], nums[start]

            # Recursively fill next position
            backtrack(start + 1)

            # Backtrack: restore original order
            nums[start], nums[i] = nums[i], nums[start]

    backtrack(0)
    return result


def main():
    """Test the permute functions with example cases."""
    test_cases = [
        [1, 2, 3],
        [0, 1],
        [1],
        [1, 2],
        [1, 2, 3, 4],
    ]

    for i, nums in enumerate(test_cases):
        result1 = permute(nums[:])  # Copy to avoid modification
        result2 = permute_swap(nums[:])  # Copy to avoid modification

        # Sort for comparison (order may vary)
        result1.sort()
        result2.sort()

        status1 = "✓"
        status2 = "✓" if result1 == result2 else "✗"

        print(f"Test {i+1}:")
        print(f"  Input:           {nums}")
        print(f"  Backtrack result: {len(result1)} permutations {status1}")
        print(f"  Swap result:     {len(result2)} permutations {status2}")
        if len(nums) <= 3:  # Only show full results for small inputs
            print(f"  All permutations: {result1}")
        print()


if __name__ == "__main__":
    main()