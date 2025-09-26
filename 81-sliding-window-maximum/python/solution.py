from typing import List
from collections import deque


def max_sliding_window(nums: List[int], k: int) -> List[int]:
    """
    Find the maximum value in each sliding window of size k.

    Args:
        nums: List of integers
        k: Size of the sliding window

    Returns:
        List containing the maximum value in each window

    Time Complexity: O(n) - Each element is processed at most twice
    Space Complexity: O(k) - Deque stores at most k elements
    """
    if not nums or k == 0:
        return []

    if k == 1:
        return nums

    # Deque to store indices in decreasing order of values
    dq = deque()
    result = []

    for i in range(len(nums)):
        # Remove indices outside current window
        while dq and dq[0] <= i - k:
            dq.popleft()

        # Remove indices of smaller elements (they'll never be maximum)
        while dq and nums[dq[-1]] <= nums[i]:
            dq.pop()

        # Add current index
        dq.append(i)

        # Add maximum to result when window is complete
        if i >= k - 1:
            result.append(nums[dq[0]])

    return result


def main():
    """Test the max_sliding_window function with example cases."""
    test_cases = [
        ([1, 3, -1, -3, 5, 3, 6, 7], 3),
        ([1], 1),
        ([1, -1], 1),
        ([9, 11], 2),
        ([4, -2], 2),
        ([1, 3, 1, 2, 0, 5], 3),
        ([7, 2, 4], 2),
        ([1, 3, -1, -3, 5, 3, 6, 7], 1),
    ]

    expected = [
        [3, 3, 5, 5, 6, 7],
        [1],
        [1, -1],
        [11],
        [4],
        [3, 3, 2, 5],
        [7, 4],
        [1, 3, -1, -3, 5, 3, 6, 7],
    ]

    for i, (nums, k) in enumerate(test_cases):
        result = max_sliding_window(nums, k)
        status = "✓" if result == expected[i] else "✗"
        print(f"Test {i+1}: {status}")
        print(f"  Input:    nums = {nums}, k = {k}")
        print(f"  Output:   {result}")
        print(f"  Expected: {expected[i]}")
        print()


if __name__ == "__main__":
    main()