from typing import List


def combination_sum(candidates: List[int], target: int) -> List[List[int]]:
    """
    Find all unique combinations that sum to target.

    Args:
        candidates: List of distinct positive integers
        target: Target sum

    Returns:
        List of all unique combinations that sum to target

    Time Complexity: O(N^(T/M)) where N is candidates length, T is target, M is minimal value
    Space Complexity: O(T/M) for recursion depth
    """
    result = []
    candidates.sort()  # Sort for optimization

    def backtrack(start: int, current_combination: List[int], remaining_target: int):
        # Base case: target reached
        if remaining_target == 0:
            result.append(current_combination[:])  # Make a copy
            return

        # Try each candidate starting from start index
        for i in range(start, len(candidates)):
            candidate = candidates[i]

            # If candidate is larger than remaining target, no need to continue
            if candidate > remaining_target:
                break

            # Include current candidate
            current_combination.append(candidate)

            # Recursively search with same start index (can reuse same number)
            backtrack(i, current_combination, remaining_target - candidate)

            # Backtrack: remove current candidate
            current_combination.pop()

    backtrack(0, [], target)
    return result


def main():
    """Test the combination_sum function with example cases."""
    test_cases = [
        ([2, 3, 6, 7], 7),
        ([2, 3, 5], 8),
        ([2], 1),
        ([1], 1),
        ([1], 2),
        ([2, 3, 4, 7], 7),
        ([8, 7, 4, 3], 11),
    ]

    expected = [
        [[2, 2, 3], [7]],
        [[2, 2, 2, 2], [2, 3, 3], [3, 5]],
        [],
        [[1]],
        [[1, 1]],
        [[3, 4], [7]],
        [[3, 4, 4], [3, 8], [4, 7]],
    ]

    for i, (candidates, target) in enumerate(test_cases):
        result = combination_sum(candidates, target)
        # Sort for comparison (order may vary)
        result.sort()
        expected[i].sort()

        status = "✓" if result == expected[i] else "✗"
        print(f"Test {i+1}: {status}")
        print(f"  Input:    candidates = {candidates}, target = {target}")
        print(f"  Output:   {result}")
        print(f"  Expected: {expected[i]}")
        print()


if __name__ == "__main__":
    main()