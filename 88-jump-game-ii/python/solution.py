from typing import List


def jump(nums: List[int]) -> int:
    """
    Find minimum number of jumps to reach the last index.

    Args:
        nums: Array of non-negative integers representing jump lengths

    Returns:
        Minimum number of jumps to reach last index

    Time Complexity: O(n) - Each position visited at most once
    Space Complexity: O(1) - Only using constant extra space
    """
    if len(nums) <= 1:
        return 0

    jumps = 0
    current_end = 0  # End of current jump range
    farthest = 0     # Farthest position reachable

    # We don't need to process last element since we're already trying to reach it
    for i in range(len(nums) - 1):
        # Update farthest reachable position
        farthest = max(farthest, i + nums[i])

        # If we've reached the end of current jump range
        if i == current_end:
            jumps += 1
            current_end = farthest

            # Early termination if we can reach the end
            if current_end >= len(nums) - 1:
                break

    return jumps


def jump_dp(nums: List[int]) -> int:
    """
    Alternative DP solution (less efficient but more intuitive).

    Time Complexity: O(n²) in worst case
    Space Complexity: O(n) for DP array
    """
    n = len(nums)
    if n <= 1:
        return 0

    # dp[i] = minimum jumps to reach index i
    dp = [float('inf')] * n
    dp[0] = 0

    for i in range(n):
        if dp[i] == float('inf'):
            continue

        # Try all possible jumps from position i
        for j in range(1, min(nums[i] + 1, n - i)):
            dp[i + j] = min(dp[i + j], dp[i] + 1)

    return int(dp[n - 1]) if dp[n - 1] != float('inf') else -1


def main():
    """Test the jump functions with example cases."""
    test_cases = [
        [2, 3, 1, 1, 4],
        [2, 3, 0, 1, 4],
        [1],
        [1, 2],
        [1, 1, 1, 1],
        [2, 1],
        [5, 9, 3, 2, 1, 0, 2, 3, 3, 1, 0, 0],
    ]

    expected = [2, 2, 0, 1, 3, 1, 3]

    for i, nums in enumerate(test_cases):
        result1 = jump(nums[:])
        result2 = jump_dp(nums[:])

        status1 = "✓" if result1 == expected[i] else "✗"
        status2 = "✓" if result2 == expected[i] else "✗"

        print(f"Test {i+1}:")
        print(f"  Input:      {nums}")
        print(f"  Greedy:     {result1} {status1}")
        print(f"  DP:         {result2} {status2}")
        print(f"  Expected:   {expected[i]}")
        print()


if __name__ == "__main__":
    main()